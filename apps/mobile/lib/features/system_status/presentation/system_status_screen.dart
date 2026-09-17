import 'package:flutter/material.dart';

import '../domain/readiness.dart';

class SystemStatusScreen extends StatefulWidget {
  const SystemStatusScreen({super.key, required this.fetchReadiness});

  final Future<Readiness> Function() fetchReadiness;

  @override
  State<SystemStatusScreen> createState() => _SystemStatusScreenState();
}

class _SystemStatusScreenState extends State<SystemStatusScreen> {
  late final Future<Readiness> _readiness = widget.fetchReadiness();

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Status sistem')),
      body: FutureBuilder(
        future: _readiness,
        builder: (context, snapshot) => ListView(
          padding: const EdgeInsets.all(24),
          children: switch (snapshot.data) {
            null => [const Text('Memeriksa layanan…')],
            Ready(:final dependencies) => [
              _Headline('Semua layanan berjalan'),
              for (final name in dependencies) Text('$name: ok'),
            ],
            Unreachable(:final message, :final requestId) => [
              _Headline('API tidak dapat dihubungi'),
              Text(message),
              if (requestId != null) Text('ID permintaan: $requestId'),
            ],
          },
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
