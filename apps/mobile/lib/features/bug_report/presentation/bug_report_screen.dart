import 'dart:developer' as developer;

import 'package:flutter/material.dart';

import '../../../core/http/api_result.dart';
import '../domain/bug_report.dart';

class BugReportScreen extends StatefulWidget {
  const BugReportScreen({super.key, required this.createBugReport});

  final Future<CreateBugReportResult> Function({required String title, required String description})
  createBugReport;

  @override
  State<BugReportScreen> createState() => _BugReportScreenState();
}

class _BugReportScreenState extends State<BugReportScreen> {
  final _title = TextEditingController();
  final _description = TextEditingController();

  /// Null until the first send finishes, and after a response that breaks the contract.
  CreateBugReportResult? _result;
  bool _contractBroken = false;
  bool _sending = false;

  @override
  void dispose() {
    _title.dispose();
    _description.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    setState(() => _sending = true);
    CreateBugReportResult? result;
    var contractBroken = false;
    try {
      result = await widget.createBugReport(title: _title.text, description: _description.text);
    } on ApiContractError catch (error, stackTrace) {
      developer.log(
        'Bug report was not accepted',
        name: 'hris.api',
        error: error,
        stackTrace: stackTrace,
      );
      contractBroken = true;
    }
    if (!mounted) return;
    setState(() {
      _result = result;
      _contractBroken = contractBroken;
      _sending = false;
      if (result is BugReportCreated) {
        _title.clear();
        _description.clear();
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    final fieldErrors = switch (_result) {
      BugReportInvalid(:final fieldErrors) => fieldErrors,
      _ => const <BugReportField, String>{},
    };

    return Scaffold(
      appBar: AppBar(title: const Text('Laporkan bug')),
      body: ListView(
        padding: const EdgeInsets.all(24),
        children: [
          TextField(
            controller: _title,
            textInputAction: TextInputAction.next,
            decoration: InputDecoration(
              labelText: 'Judul',
              errorText: fieldErrors[BugReportField.title],
            ),
          ),
          const SizedBox(height: 16),
          TextField(
            controller: _description,
            minLines: 4,
            maxLines: 8,
            decoration: InputDecoration(
              labelText: 'Deskripsi',
              alignLabelWithHint: true,
              errorText: fieldErrors[BugReportField.description],
            ),
          ),
          const SizedBox(height: 24),
          Align(
            alignment: Alignment.centerLeft,
            child: FilledButton(
              onPressed: _sending ? null : _submit,
              child: Text(_sending ? 'Mengirim…' : 'Kirim laporan'),
            ),
          ),
          const SizedBox(height: 16),
          ...switch (_result) {
            _ when _contractBroken => [
              const Text('Respons server tidak sesuai kontrak API. Hubungi tim pengembang.'),
            ],
            null || BugReportInvalid() => const <Widget>[],
            BugReportCreated(:final id) => [
              Text('Terima kasih, laporan terkirim. ID laporan: $id'),
            ],
            BugReportDisabled() => [const Text('Fitur pelaporan bug sedang dinonaktifkan.')],
            BugReportFailed(:final message, :final requestId) => [
              const Text('Laporan gagal dikirim.'),
              Text(message),
              if (requestId != null)
                Text('ID permintaan: $requestId', style: Theme.of(context).textTheme.bodySmall),
            ],
          },
        ],
      ),
    );
  }
}
