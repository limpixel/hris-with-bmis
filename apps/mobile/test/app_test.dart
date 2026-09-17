import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:hris_mobile/app.dart';
import 'package:hris_mobile/core/config/app_config.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

App appWith({required bool bugReportEnabled, List<Uri>? requested}) {
  final httpClient = MockClient((request) async {
    requested?.add(request.url);
    return switch (request.url.path) {
      '/api/readyz' => http.Response(
        jsonEncode({
          'status': 'ok',
          'checks': {'postgres': 'ok'},
        }),
        200,
      ),
      '/api/v1/feature-flags' => http.Response(
        jsonEncode({
          'flags': {'bug_report': bugReportEnabled},
        }),
        200,
      ),
      _ => http.Response('not found', 404),
    };
  });
  return App(
    config: AppConfig(apiOrigin: Uri.parse('http://10.0.2.2:8080')),
    httpClient: httpClient,
  );
}

void main() {
  testWidgets('opens on the system status screen backed by the configured API', (tester) async {
    final requested = <Uri>[];
    await tester.pumpWidget(appWith(bugReportEnabled: false, requested: requested));
    await tester.pumpAndSettle();

    expect(find.text('Status sistem'), findsOneWidget);
    expect(find.text('Semua layanan berjalan'), findsOneWidget);
    expect(
      requested,
      containsAll([
        Uri.parse('http://10.0.2.2:8080/api/readyz'),
        Uri.parse('http://10.0.2.2:8080/api/v1/feature-flags'),
      ]),
    );
  });

  testWidgets('opens the bug report form from the status screen while the flag is on', (
    tester,
  ) async {
    await tester.pumpWidget(appWith(bugReportEnabled: true));
    await tester.pumpAndSettle();

    await tester.tap(find.byTooltip('Laporkan bug'));
    await tester.pumpAndSettle();

    expect(find.text('Kirim laporan'), findsOneWidget);
  });

  testWidgets('config error screen names the invalid setting', (tester) async {
    await tester.pumpWidget(const ConfigErrorApp(message: 'API_ORIGIN is not set'));

    expect(find.text('Konfigurasi aplikasi tidak valid'), findsOneWidget);
    expect(find.text('API_ORIGIN is not set'), findsOneWidget);
  });
}
