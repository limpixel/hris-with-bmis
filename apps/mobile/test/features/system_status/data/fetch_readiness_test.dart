import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:hris_mobile/core/http/api_client.dart';
import 'package:hris_mobile/core/http/api_result.dart';
import 'package:hris_mobile/features/system_status/data/fetch_readiness.dart';
import 'package:hris_mobile/features/system_status/domain/readiness.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

ApiClient clientRespondingWith(http.Response response) {
  return ApiClient(
    httpClient: MockClient((_) async => response),
    origin: Uri.parse('http://10.0.2.2:8080'),
  );
}

void main() {
  test('reports ready with dependency names in alphabetical order', () async {
    final client = clientRespondingWith(
      http.Response(
        jsonEncode({
          'status': 'ok',
          'checks': {'redis': 'ok', 'postgres': 'ok'},
        }),
        200,
      ),
    );

    final readiness = await fetchReadiness(client);

    expect(
      readiness,
      isA<Ready>().having((ready) => ready.dependencies, 'dependencies', ['postgres', 'redis']),
    );
  });

  test('reports unreachable with the client message when the response is unexpected', () async {
    final client = clientRespondingWith(
      http.Response('Bad Gateway', 502, headers: {'x-request-id': 'req-9'}),
    );

    final readiness = await fetchReadiness(client);

    expect(
      readiness,
      isA<Unreachable>()
          .having((unreachable) => unreachable.message, 'message', isNotEmpty)
          .having((unreachable) => unreachable.requestId, 'requestId', 'req-9'),
    );
  });

  test('rejects a 200 body whose checks are not all ok', () async {
    final client = clientRespondingWith(
      http.Response(
        jsonEncode({
          'status': 'ok',
          'checks': {'redis': 'down'},
        }),
        200,
      ),
    );

    await expectLater(fetchReadiness(client), throwsA(isA<ApiContractError>()));
  });
}
