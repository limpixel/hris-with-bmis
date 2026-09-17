import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:hris_mobile/core/http/api_result.dart';
import 'package:hris_mobile/features/feature_flags/domain/feature_flags.dart';
import 'package:hris_mobile/features/system_status/domain/readiness.dart';
import 'package:hris_mobile/features/system_status/presentation/system_status_screen.dart';

Widget screenWith(
  Future<Readiness> Function() fetchReadiness, {
  Future<FeatureFlags> Function()? fetchFeatureFlags,
  void Function(BuildContext context)? openBugReport,
}) {
  return MaterialApp(
    home: SystemStatusScreen(
      fetchReadiness: fetchReadiness,
      fetchFeatureFlags: fetchFeatureFlags ?? () async => FeatureFlags.allOff,
      openBugReport: openBugReport ?? (_) {},
    ),
  );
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

  testWidgets('lists the failing dependencies and request ID when the API is not ready', (
    tester,
  ) async {
    await tester.pumpWidget(
      screenWith(() async => const NotReady(failing: ['redis'], requestId: 'req-7')),
    );
    await tester.pumpAndSettle();

    expect(find.text('Sebagian layanan tidak tersedia'), findsOneWidget);
    expect(find.text('redis: tidak tersedia'), findsOneWidget);
    expect(find.text('ID permintaan: req-7'), findsOneWidget);
  });

  testWidgets('asks to contact the developers when the response breaks the contract', (
    tester,
  ) async {
    await tester.pumpWidget(
      screenWith(
        () async => throw ApiContractError(
          path: '/readyz',
          requestId: 'req-2',
          cause: const FormatException('bad body'),
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(
      find.text('Respons server tidak sesuai kontrak API. Hubungi tim pengembang.'),
      findsOneWidget,
    );
  });

  testWidgets('checks again and shows the new result when Periksa ulang is tapped', (tester) async {
    final answers = <Readiness>[
      const Unreachable(message: 'Could not reach the server', requestId: null),
      const Ready(['postgres', 'redis']),
    ];
    await tester.pumpWidget(screenWith(() async => answers.removeAt(0)));
    await tester.pumpAndSettle();
    expect(find.text('API tidak dapat dihubungi'), findsOneWidget);

    await tester.tap(find.text('Periksa ulang'));
    await tester.pumpAndSettle();

    expect(find.text('Semua layanan berjalan'), findsOneWidget);
    expect(find.text('API tidak dapat dihubungi'), findsNothing);
  });

  testWidgets('disables Periksa ulang while a check is running', (tester) async {
    final second = Completer<Readiness>();
    final answers = [
      Future.value(const Ready(['postgres'])),
      second.future,
    ];
    await tester.pumpWidget(screenWith(() => answers.removeAt(0)));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Periksa ulang'));
    await tester.pump();

    final button = tester.widget<OutlinedButton>(find.widgetWithText(OutlinedButton, 'Memeriksa…'));
    expect(button.onPressed, isNull);
    expect(find.text('Semua layanan berjalan'), findsOneWidget);

    second.complete(const Ready(['postgres']));
    await tester.pumpAndSettle();
    expect(find.text('Periksa ulang'), findsOneWidget);
  });

  testWidgets('checks again when the list is pulled down', (tester) async {
    final answers = <Readiness>[
      const NotReady(failing: ['redis'], requestId: 'req-1'),
      const Ready(['postgres', 'redis']),
    ];
    await tester.pumpWidget(screenWith(() async => answers.removeAt(0)));
    await tester.pumpAndSettle();

    await tester.fling(find.text('Sebagian layanan tidak tersedia'), const Offset(0, 400), 1000);
    await tester.pumpAndSettle();

    expect(find.text('Semua layanan berjalan'), findsOneWidget);
  });

  group('bug report button', () {
    testWidgets('opens the bug report form while its flag is enabled', (tester) async {
      var opened = 0;
      await tester.pumpWidget(
        screenWith(
          () async => const Ready(['postgres']),
          fetchFeatureFlags: () async => const FeatureFlags(bugReport: true),
          openBugReport: (_) => opened++,
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byTooltip('Laporkan bug'));

      expect(opened, 1);
    });

    testWidgets('is hidden while its flag is disabled', (tester) async {
      await tester.pumpWidget(screenWith(() async => const Ready(['postgres'])));
      await tester.pumpAndSettle();

      expect(find.byTooltip('Laporkan bug'), findsNothing);
    });

    testWidgets('is hidden when the flags response breaks the contract', (tester) async {
      await tester.pumpWidget(
        screenWith(
          () async => const Ready(['postgres']),
          fetchFeatureFlags: () async => throw ApiContractError(
            path: '/v1/feature-flags',
            requestId: null,
            cause: const FormatException('bad body'),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.byTooltip('Laporkan bug'), findsNothing);
      expect(find.text('Semua layanan berjalan'), findsOneWidget);
    });

    testWidgets('appears after pulling down once the flag is switched on', (tester) async {
      final flags = [const FeatureFlags(bugReport: false), const FeatureFlags(bugReport: true)];
      await tester.pumpWidget(
        screenWith(
          () async => const Ready(['postgres']),
          fetchFeatureFlags: () async => flags.removeAt(0),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.byTooltip('Laporkan bug'), findsNothing);

      await tester.fling(find.text('Semua layanan berjalan'), const Offset(0, 400), 1000);
      await tester.pumpAndSettle();

      expect(find.byTooltip('Laporkan bug'), findsOneWidget);
    });
  });
}
