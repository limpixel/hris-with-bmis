import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:hris_mobile/core/http/api_result.dart';
import 'package:hris_mobile/features/bug_report/domain/bug_report.dart';
import 'package:hris_mobile/features/bug_report/presentation/bug_report_screen.dart';

typedef Sent = ({String title, String description});

Widget screenWith(Future<CreateBugReportResult> Function(Sent sent) respond, {List<Sent>? sent}) {
  return MaterialApp(
    home: BugReportScreen(
      createBugReport: ({required title, required description}) {
        final report = (title: title, description: description);
        sent?.add(report);
        return respond(report);
      },
    ),
  );
}

Future<void> fillAndSubmit(WidgetTester tester) async {
  await tester.enterText(find.widgetWithText(TextField, 'Judul'), 'Tombol simpan');
  await tester.enterText(
    find.widgetWithText(TextField, 'Deskripsi'),
    'Tombol simpan tidak merespons',
  );
  await tester.tap(find.text('Kirim laporan'));
}

String fieldText(WidgetTester tester, String label) =>
    tester.widget<TextField>(find.widgetWithText(TextField, label)).controller!.text;

void main() {
  testWidgets('sends what was typed, then shows the report id and clears the form', (tester) async {
    final sent = <Sent>[];
    await tester.pumpWidget(
      screenWith((_) async => const BugReportCreated('report-1'), sent: sent),
    );

    await fillAndSubmit(tester);
    await tester.pumpAndSettle();

    expect(sent, [(title: 'Tombol simpan', description: 'Tombol simpan tidak merespons')]);
    expect(find.text('Terima kasih, laporan terkirim. ID laporan: report-1'), findsOneWidget);
    expect(fieldText(tester, 'Judul'), isEmpty);
    expect(fieldText(tester, 'Deskripsi'), isEmpty);
  });

  testWidgets('shows each error under its field and keeps what was typed', (tester) async {
    await tester.pumpWidget(
      screenWith(
        (_) async => const BugReportInvalid({BugReportField.title: 'Judul minimal 5 karakter.'}),
      ),
    );

    await fillAndSubmit(tester);
    await tester.pumpAndSettle();

    final title = tester.widget<TextField>(find.widgetWithText(TextField, 'Judul'));
    final description = tester.widget<TextField>(find.widgetWithText(TextField, 'Deskripsi'));
    expect(title.decoration!.errorText, 'Judul minimal 5 karakter.');
    expect(description.decoration!.errorText, isNull);
    expect(fieldText(tester, 'Judul'), 'Tombol simpan');
  });

  testWidgets('disables the button while the report is being sent', (tester) async {
    final pending = Completer<CreateBugReportResult>();
    await tester.pumpWidget(screenWith((_) => pending.future));

    await fillAndSubmit(tester);
    await tester.pump();

    final button = tester.widget<FilledButton>(find.widgetWithText(FilledButton, 'Mengirim…'));
    expect(button.onPressed, isNull);

    pending.complete(const BugReportCreated('report-1'));
    await tester.pumpAndSettle();
    expect(find.text('Kirim laporan'), findsOneWidget);
  });

  testWidgets('says the feature was switched off when the API rejects the report', (tester) async {
    await tester.pumpWidget(screenWith((_) async => const BugReportDisabled()));

    await fillAndSubmit(tester);
    await tester.pumpAndSettle();

    expect(find.text('Fitur pelaporan bug sedang dinonaktifkan.'), findsOneWidget);
  });

  testWidgets('shows the message and request id when the report could not be stored', (
    tester,
  ) async {
    await tester.pumpWidget(
      screenWith(
        (_) async =>
            const BugReportFailed(message: 'Could not reach the server', requestId: 'req-3'),
      ),
    );

    await fillAndSubmit(tester);
    await tester.pumpAndSettle();

    expect(find.text('Laporan gagal dikirim.'), findsOneWidget);
    expect(find.text('Could not reach the server'), findsOneWidget);
    expect(find.text('ID permintaan: req-3'), findsOneWidget);
    expect(fieldText(tester, 'Judul'), 'Tombol simpan');
  });

  testWidgets('asks to contact the developers when the response breaks the contract', (
    tester,
  ) async {
    await tester.pumpWidget(
      screenWith(
        (_) async => throw ApiContractError(
          path: '/v1/bug-reports',
          requestId: 'req-2',
          cause: const FormatException('bad body'),
        ),
      ),
    );

    await fillAndSubmit(tester);
    await tester.pumpAndSettle();

    expect(
      find.text('Respons server tidak sesuai kontrak API. Hubungi tim pengembang.'),
      findsOneWidget,
    );
    expect(find.text('Kirim laporan'), findsOneWidget);
  });
}
