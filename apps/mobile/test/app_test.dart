import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:hris_mobile/app.dart';
import 'package:hris_mobile/core/config/app_config.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

void main() {
  testWidgets('opens on the system status screen backed by the configured API', (tester) async {
    late Uri requested;
    final httpClient = MockClient((request) async {
      requested = request.url;
      return http.Response(
        jsonEncode({
          'status': 'ok',
          'checks': {'postgres': 'ok'},
        }),
        200,
      );
    });

    await tester.pumpWidget(
      App(
        config: AppConfig(apiOrigin: Uri.parse('http://10.0.2.2:8080')),
        httpClient: httpClient,
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('Status sistem'), findsOneWidget);
    expect(find.text('Semua layanan berjalan'), findsOneWidget);
    expect(requested, Uri.parse('http://10.0.2.2:8080/api/readyz'));
  });

  testWidgets('config error screen names the invalid setting', (tester) async {
    await tester.pumpWidget(const ConfigErrorApp(message: 'API_ORIGIN is not set'));

    expect(find.text('Konfigurasi aplikasi tidak valid'), findsOneWidget);
    expect(find.text('API_ORIGIN is not set'), findsOneWidget);
  });
}
