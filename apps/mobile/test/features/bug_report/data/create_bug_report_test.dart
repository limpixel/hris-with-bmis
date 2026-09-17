import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:hris_mobile/core/http/api_client.dart';
import 'package:hris_mobile/core/http/api_result.dart';
import 'package:hris_mobile/features/bug_report/data/create_bug_report.dart';
import 'package:hris_mobile/features/bug_report/domain/bug_report.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

const title = 'Tombol simpan';
const description = 'Tombol simpan tidak merespons';

ApiClient clientRespondingWith(int status, Object? body, {void Function(http.Request)? onRequest}) {
  return ApiClient(
    httpClient: MockClient((request) async {
      onRequest?.call(request);
      return http.Response(jsonEncode(body), status);
    }),
    origin: Uri.parse('http://10.0.2.2:8080'),
  );
}

Map<String, Object?> errorEnvelope(String code, {List<Map<String, String>>? details}) => {
  'error': {
    'code': code,
    'message': 'Server message for $code',
    'details': ?details,
    'request_id': 'req-1',
  },
};

Future<CreateBugReportResult> send(ApiClient client) =>
    createBugReport(client, title: title, description: description);

void main() {
  test('posts the report from the mobile platform and returns its id', () async {
    late http.Request sent;
    final client = clientRespondingWith(201, {
      'id': 'report-1',
      'title': title,
      'description': description,
      'platform': 'mobile',
      'created_at': '2026-09-17T08:04:05Z',
    }, onRequest: (request) => sent = request);

    final result = await send(client);

    expect(result, isA<BugReportCreated>().having((created) => created.id, 'id', 'report-1'));
    expect(sent.method, 'POST');
    expect(sent.url, Uri.parse('http://10.0.2.2:8080/api/v1/bug-reports'));
    expect(jsonDecode(sent.body), {
      'title': title,
      'description': description,
      'platform': 'mobile',
    });
  });

  test('explains each invalid field in Indonesian', () async {
    final client = clientRespondingWith(
      400,
      errorEnvelope(
        'VALIDATION_FAILED',
        details: [
          {'field': 'title', 'code': 'TOO_SHORT'},
          {'field': 'description', 'code': 'REQUIRED'},
        ],
      ),
    );

    final result = await send(client);

    expect(
      result,
      isA<BugReportInvalid>().having((invalid) => invalid.fieldErrors, 'fieldErrors', {
        BugReportField.title: 'Judul minimal 5 karakter.',
        BugReportField.description: 'Deskripsi wajib diisi.',
      }),
    );
  });

  test('reports a failure when only the platform is invalid, which the user cannot fix', () async {
    final client = clientRespondingWith(
      400,
      errorEnvelope(
        'VALIDATION_FAILED',
        details: [
          {'field': 'platform', 'code': 'INVALID'},
        ],
      ),
    );

    expect(await send(client), isA<BugReportFailed>());
  });

  test('reports the feature as disabled', () async {
    final client = clientRespondingWith(404, errorEnvelope('FEATURE_DISABLED'));

    expect(await send(client), isA<BugReportDisabled>());
  });

  test('reports a failure with the message and request id when the database is down', () async {
    final client = clientRespondingWith(503, errorEnvelope('DEPENDENCY_UNAVAILABLE'));

    expect(
      await send(client),
      isA<BugReportFailed>()
          .having(
            (failed) => failed.message,
            'message',
            'Server message for DEPENDENCY_UNAVAILABLE',
          )
          .having((failed) => failed.requestId, 'requestId', 'req-1'),
    );
  });

  test('throws ApiContractError when a created report breaks the contract', () async {
    final client = clientRespondingWith(201, {'id': 42});

    await expectLater(send(client), throwsA(isA<ApiContractError>()));
  });
}
