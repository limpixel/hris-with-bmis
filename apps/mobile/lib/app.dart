import 'package:flutter/material.dart';
import 'package:http/http.dart' as http;

import 'core/config/app_config.dart';
import 'core/http/api_client.dart';
import 'features/bug_report/data/create_bug_report.dart';
import 'features/bug_report/presentation/bug_report_screen.dart';
import 'features/feature_flags/data/fetch_feature_flags.dart';
import 'features/system_status/data/fetch_readiness.dart';
import 'features/system_status/presentation/system_status_screen.dart';

final _theme = ThemeData(colorSchemeSeed: Colors.indigo);

class App extends StatelessWidget {
  App({super.key, required AppConfig config, required http.Client httpClient})
    : _apiClient = ApiClient(httpClient: httpClient, origin: config.apiOrigin);

  final ApiClient _apiClient;

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'HRIS',
      theme: _theme,
      home: SystemStatusScreen(
        fetchReadiness: () => fetchReadiness(_apiClient),
        fetchFeatureFlags: () => fetchFeatureFlags(_apiClient),
        openBugReport: (context) => Navigator.of(context).push(
          MaterialPageRoute<void>(
            builder: (_) => BugReportScreen(
              createBugReport: ({required title, required description}) =>
                  createBugReport(_apiClient, title: title, description: description),
            ),
          ),
        ),
      ),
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
