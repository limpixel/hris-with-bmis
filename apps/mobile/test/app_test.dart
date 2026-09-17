import 'package:flutter_test/flutter_test.dart';
import 'package:hris_mobile/app.dart';
import 'package:hris_mobile/core/config/app_config.dart';

void main() {
  testWidgets('shows the app title', (tester) async {
    await tester.pumpWidget(App(config: AppConfig(apiOrigin: Uri.parse('http://10.0.2.2:8080'))));

    expect(find.text('HRIS'), findsOneWidget);
  });

  testWidgets('config error screen names the invalid setting', (tester) async {
    await tester.pumpWidget(const ConfigErrorApp(message: 'API_ORIGIN is not set'));

    expect(find.text('Konfigurasi aplikasi tidak valid'), findsOneWidget);
    expect(find.text('API_ORIGIN is not set'), findsOneWidget);
  });
}
