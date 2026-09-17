import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:http/http.dart' as http;

import 'app.dart';
import 'core/config/app_config.dart';

void main() {
  final AppConfig config;
  try {
    config = AppConfig.fromEnvironment(isRelease: kReleaseMode);
  } on ConfigException catch (error) {
    runApp(ConfigErrorApp(message: error.message));
    return;
  }
  runApp(App(config: config, httpClient: http.Client()));
}
