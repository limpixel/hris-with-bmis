import 'package:flutter_test/flutter_test.dart';
import 'package:hris_mobile/app.dart';

void main() {
  testWidgets('shows the app title', (tester) async {
    await tester.pumpWidget(const App());

    expect(find.text('HRIS'), findsOneWidget);
  });
}
