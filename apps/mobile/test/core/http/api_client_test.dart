import 'dart:convert';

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
}
