import 'dart:developer' as developer;

import 'package:flutter/material.dart';

import '../../../core/http/api_result.dart';
import '../domain/readiness.dart';

class SystemStatusScreen extends StatefulWidget {
  const SystemStatusScreen({super.key, required this.fetchReadiness});

  final Future<Readiness> Function() fetchReadiness;

  @override
  State<SystemStatusScreen> createState() => _SystemStatusScreenState();
}

class _SystemStatusScreenState extends State<SystemStatusScreen> {
  /// Null until the first check finishes, and after a response that breaks the contract.
  Readiness? _readiness;
  bool _contractBroken = false;
  bool _checking = true;

  @override
  void initState() {
    super.initState();
    _check();
  }

  Future<void> _refresh() {
    setState(() => _checking = true);
    return _check();
  }

  Future<void> _check() async {
    Readiness? readiness;
    var contractBroken = false;
    try {
      readiness = await widget.fetchReadiness();
    } on ApiContractError catch (error, stackTrace) {
      developer.log(
        'Readiness check failed',
        name: 'hris.api',
        error: error,
        stackTrace: stackTrace,
      );
      contractBroken = true;
    }
    if (!mounted) return;
    setState(() {
      _readiness = readiness;
      _contractBroken = contractBroken;
      _checking = false;
    });
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Status sistem')),
      body: RefreshIndicator(
        onRefresh: _refresh,
        child: ListView(
          physics: const AlwaysScrollableScrollPhysics(),
          padding: const EdgeInsets.all(24),
          children: [
            ...switch (_readiness) {
              _ when _contractBroken => [
                const Text('Respons server tidak sesuai kontrak API. Hubungi tim pengembang.'),
              ],
              null => [const Text('Memeriksa layanan…')],
              Ready(:final dependencies) => [
                const _Headline('Semua layanan berjalan'),
                for (final name in dependencies) Text('$name: ok'),
              ],
              NotReady(:final failing, :final requestId) => [
                const _Headline('Sebagian layanan tidak tersedia'),
                for (final name in failing) Text('$name: tidak tersedia'),
                if (requestId != null) _RequestId(requestId),
              ],
              Unreachable(:final message, :final requestId) => [
                const _Headline('API tidak dapat dihubungi'),
                Text(message),
                if (requestId != null) _RequestId(requestId),
              ],
            },
            const SizedBox(height: 24),
            Align(
              alignment: Alignment.centerLeft,
              child: OutlinedButton(
                onPressed: _checking ? null : _refresh,
                child: Text(_checking ? 'Memeriksa…' : 'Periksa ulang'),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _Headline extends StatelessWidget {
  const _Headline(this.text);

  final String text;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 8),
      child: Text(text, style: Theme.of(context).textTheme.titleMedium),
    );
  }
}

class _RequestId extends StatelessWidget {
  const _RequestId(this.requestId);

  final String requestId;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(top: 8),
      child: Text('ID permintaan: $requestId', style: Theme.of(context).textTheme.bodySmall),
    );
  }
}
