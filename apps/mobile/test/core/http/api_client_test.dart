import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:hris_mobile/core/http/api_client.dart';
import 'package:hris_mobile/core/http/api_result.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

final origin = Uri.parse('http://10.0.2.2:8080');

/// Decodes `{"status": "ok"}`, the shape of the liveness probe.
String decodeStatus(Object? json) {
  if (json is Map<String, Object?> && json['status'] == 'ok') return 'ok';
  throw const FormatException('expected {"status": "ok"}');
}

http.Response jsonResponse(Object? body, int status, {Map<String, String> headers = const {}}) {
  return http.Response(
    jsonEncode(body),
    status,
    headers: {'content-type': 'application/json', ...headers},
  );
}

void main() {
  test('returns the decoded body of a 2xx response that matches the contract', () async {
    final client = ApiClient(
      httpClient: MockClient((_) async => jsonResponse({'status': 'ok'}, 200)),
      origin: origin,
    );

    final result = await client.getJson('/healthz', decodeStatus);

    expect(result, isA<ApiSuccess<String>>().having((success) => success.data, 'data', 'ok'));
  });

  test('throws ApiContractError when a 2xx body does not match the contract', () async {
    final client = ApiClient(
      httpClient: MockClient(
        (_) async => jsonResponse({'status': 'up'}, 200, headers: {'x-request-id': 'req-1'}),
      ),
      origin: origin,
    );

    await expectLater(
      client.getJson('/healthz', decodeStatus),
      throwsA(
        isA<ApiContractError>()
            .having((error) => error.path, 'path', '/healthz')
            .having((error) => error.requestId, 'requestId', 'req-1'),
      ),
    );
  });

  test('throws ApiContractError when a 2xx body is not JSON', () async {
    final client = ApiClient(
      httpClient: MockClient((_) async => http.Response('<html></html>', 200)),
      origin: origin,
    );

    await expectLater(client.getJson('/healthz', decodeStatus), throwsA(isA<ApiContractError>()));
  });

  test('requests JSON from <origin>/api<path>', () async {
    late http.Request sent;
    final client = ApiClient(
      httpClient: MockClient((request) async {
        sent = request;
        return jsonResponse({'status': 'ok'}, 200);
      }),
      origin: origin,
    );

    await client.getJson('/readyz', decodeStatus);

    expect(sent.method, 'GET');
    expect(sent.url, Uri.parse('http://10.0.2.2:8080/api/readyz'));
    expect(sent.headers['Accept'], 'application/json');
  });

  test('posts the body as JSON and decodes the response like getJson', () async {
    late http.Request sent;
    final client = ApiClient(
      httpClient: MockClient((request) async {
        sent = request;
        return jsonResponse({'status': 'ok'}, 201);
      }),
      origin: origin,
    );

    final result = await client.postJson('/v1/things', {'name': 'a'}, decodeStatus);

    expect(result, isA<ApiSuccess<String>>().having((success) => success.data, 'data', 'ok'));
    expect(sent.method, 'POST');
    expect(sent.url, Uri.parse('http://10.0.2.2:8080/api/v1/things'));
    expect(sent.headers['Accept'], 'application/json');
    expect(sent.headers['Content-Type'], startsWith('application/json'));
    expect(jsonDecode(sent.body), {'name': 'a'});
  });

  group('failures', () {
    test(
      'maps an error envelope to ApiFailure with the API code, details, and request ID',
      () async {
        final client = ApiClient(
          httpClient: MockClient(
            (_) async => jsonResponse(
              {
                'error': {
                  'code': 'DEPENDENCY_UNAVAILABLE',
                  'message': 'A dependency is unavailable',
                  'details': [
                    {'field': 'redis', 'code': 'UNREACHABLE'},
                  ],
                  'request_id': 'req-body',
                },
              },
              503,
              headers: {'x-request-id': 'req-header'},
            ),
          ),
          origin: origin,
        );

        final result = await client.getJson('/readyz', decodeStatus);

        final error = (result as ApiFailure<String>).error;
        expect(error.status, 503);
        expect(error.code, 'DEPENDENCY_UNAVAILABLE');
        expect(error.message, 'A dependency is unavailable');
        expect(
          [for (final detail in error.details) (detail.field, detail.code)],
          [('redis', 'UNREACHABLE')],
        );
        expect(error.requestId, 'req-body');
      },
    );

    test('treats an envelope without details as having none', () async {
      final client = ApiClient(
        httpClient: MockClient(
          (_) async => jsonResponse({
            'error': {'code': 'NOT_FOUND', 'message': 'Not found', 'request_id': 'req-4'},
          }, 404),
        ),
        origin: origin,
      );

      final result = await client.getJson('/readyz', decodeStatus);

      expect((result as ApiFailure<String>).error.details, isEmpty);
    });

    test('reports a non-2xx body that is not an envelope as an unexpected response', () async {
      final client = ApiClient(
        httpClient: MockClient(
          (_) async =>
              http.Response('<html>Bad Gateway</html>', 502, headers: {'x-request-id': 'req-5'}),
        ),
        origin: origin,
      );

      final result = await client.getJson('/readyz', decodeStatus);

      final error = (result as ApiFailure<String>).error;
      expect(error.status, 502);
      expect(error.code, ClientErrorCodes.unexpectedResponse);
      expect(error.requestId, 'req-5');
    });

    test('reports an envelope missing required fields as an unexpected response', () async {
      final client = ApiClient(
        httpClient: MockClient(
          (_) async => jsonResponse({
            'error': {'message': 'no code'},
          }, 500),
        ),
        origin: origin,
      );

      final result = await client.getJson('/readyz', decodeStatus);

      expect((result as ApiFailure<String>).error.code, ClientErrorCodes.unexpectedResponse);
    });

    test('aborts the request and reports a timeout when the API is too slow', () async {
      var aborted = false;
      final client = ApiClient(
        // Behaves like IOClient: the request ends only when its abort trigger fires.
        httpClient: MockClient.streaming((request, _) async {
          await (request as http.Abortable).abortTrigger;
          aborted = true;
          throw http.RequestAbortedException(request.url);
        }),
        origin: origin,
        timeout: const Duration(milliseconds: 10),
      );

      final result = await client.getJson('/readyz', decodeStatus);

      final error = (result as ApiFailure<String>).error;
      expect(error.status, 0);
      expect(error.code, ClientErrorCodes.timeout);
      expect(aborted, isTrue);
    });

    test('reports a network failure wrapped by the http client', () async {
      final client = ApiClient(
        httpClient: MockClient((request) async {
          throw http.ClientException('Connection refused', request.url);
        }),
        origin: origin,
      );

      final result = await client.getJson('/readyz', decodeStatus);

      final error = (result as ApiFailure<String>).error;
      expect(error.status, 0);
      expect(error.code, ClientErrorCodes.network);
    });

    test('reports an unwrapped socket or TLS failure as a network failure', () async {
      for (final exception in [
        const SocketException('Connection refused'),
        const HandshakeException('Certificate rejected'),
      ]) {
        final client = ApiClient(
          httpClient: MockClient((_) async => throw exception),
          origin: origin,
        );

        final result = await client.getJson('/readyz', decodeStatus);

        expect(
          (result as ApiFailure<String>).error.code,
          ClientErrorCodes.network,
          reason: '$exception',
        );
      }
    });
  });
}
