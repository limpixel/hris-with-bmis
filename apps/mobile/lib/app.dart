import 'package:flutter/material.dart';

import 'core/config/app_config.dart';

final _theme = ThemeData(colorSchemeSeed: Colors.indigo);

class App extends StatelessWidget {
  const App({super.key, required this.config});

  final AppConfig config;

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'HRIS',
      theme: _theme,
      home: Scaffold(appBar: AppBar(title: const Text('HRIS'))),
    );
  }
}

/// Shown instead of [App] when the build was given an invalid configuration.
class ConfigErrorApp extends StatelessWidget {
  const ConfigErrorApp({super.key, required this.message});

  final String message;

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'HRIS',
      theme: _theme,
      home: Scaffold(
        body: SafeArea(
          child: Padding(
            padding: const EdgeInsets.all(24),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              spacing: 8,
              children: [
                Text(
                  'Konfigurasi aplikasi tidak valid',
                  style: Theme.of(context).textTheme.titleLarge,
                ),
                Text(message),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
