import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:hris_mobile/core/http/api_client.dart';
import 'package:hris_mobile/core/http/api_result.dart';
import 'package:hris_mobile/features/feature_flags/data/fetch_feature_flags.dart';
import 'package:hris_mobile/features/feature_flags/domain/feature_flags.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

ApiClient clientRespondingWith(http.Response response, {void Function(http.Request)? onRequest}) {
  return ApiClient(
    httpClient: MockClient((request) async {
      onRequest?.call(request);
      return response;
    }),
    origin: Uri.parse('http://10.0.2.2:8080'),
  );
}

void main() {
  test('returns the flags reported by the API', () async {
    late Uri requested;
    final client = clientRespondingWith(
      http.Response(
        jsonEncode({
          'flags': {'bug_report': true, 'payroll': true},
        }),
        200,
      ),
      onRequest: (request) => requested = request.url,
    );

    final flags = await fetchFeatureFlags(client);

    expect(flags.bugReport, isTrue);
    expect(requested, Uri.parse('http://10.0.2.2:8080/api/v1/feature-flags'));
  });

  test('turns every flag off when the API cannot read them', () async {
    final client = clientRespondingWith(
      http.Response(
        jsonEncode({
          'error': {
            'code': 'DEPENDENCY_UNAVAILABLE',
            'message': 'Service is temporarily unavailable',
            'request_id': 'req-1',
          },
        }),
        503,
      ),
    );

    expect((await fetchFeatureFlags(client)).bugReport, isFalse);
  });

  test('turns every flag off when a proxy answers instead of the API', () async {
    final client = clientRespondingWith(http.Response('Bad Gateway', 502));

    expect(await fetchFeatureFlags(client), same(FeatureFlags.allOff));
  });

  test('throws ApiContractError when a flag is not a boolean', () async {
    final client = clientRespondingWith(
      http.Response(
        jsonEncode({
          'flags': {'bug_report': 'yes'},
        }),
        200,
      ),
    );

    await expectLater(fetchFeatureFlags(client), throwsA(isA<ApiContractError>()));
  });
}
