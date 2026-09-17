import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:hris_mobile/features/system_status/domain/readiness.dart';
import 'package:hris_mobile/features/system_status/presentation/system_status_screen.dart';

Widget screenWith(Future<Readiness> Function() fetchReadiness) {
  return MaterialApp(home: SystemStatusScreen(fetchReadiness: fetchReadiness));
}

void main() {
  testWidgets('shows a checking message while the API has not answered', (tester) async {
    final pending = Completer<Readiness>();

    await tester.pumpWidget(screenWith(() => pending.future));

    expect(find.text('Memeriksa layanan…'), findsOneWidget);
  });

  testWidgets('lists every dependency when the API is ready', (tester) async {
    await tester.pumpWidget(screenWith(() async => const Ready(['postgres', 'redis'])));
    await tester.pumpAndSettle();

    expect(find.text('Semua layanan berjalan'), findsOneWidget);
    expect(find.text('postgres: ok'), findsOneWidget);
    expect(find.text('redis: ok'), findsOneWidget);
  });

  testWidgets('shows the message and request ID when the API is unreachable', (tester) async {
    await tester.pumpWidget(
      screenWith(
        () async => const Unreachable(message: 'Could not reach the server', requestId: 'req-3'),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('API tidak dapat dihubungi'), findsOneWidget);
    expect(find.text('Could not reach the server'), findsOneWidget);
    expect(find.text('ID permintaan: req-3'), findsOneWidget);
  });
}
