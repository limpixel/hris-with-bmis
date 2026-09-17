/// Settings passed at build time with `--dart-define-from-file`.
final class AppConfig {
  const AppConfig({required this.apiOrigin});

  /// Scheme, host, and port of the API, without a path. Requests go to `<apiOrigin>/api<path>`.
  final Uri apiOrigin;

  /// Reads `API_ORIGIN` from the compile-time environment.
  factory AppConfig.fromEnvironment({required bool isRelease}) =>
      AppConfig.parse(apiOrigin: const String.fromEnvironment('API_ORIGIN'), isRelease: isRelease);

  /// Throws [ConfigException] instead of falling back to a default, so a misconfigured build
  /// never talks to the wrong server.
  static AppConfig parse({required String apiOrigin, required bool isRelease}) {
    if (apiOrigin.isEmpty) {
      throw const ConfigException('API_ORIGIN is not set');
    }
    final uri = Uri.tryParse(apiOrigin);
    // The value itself stays out of the messages: it may carry credentials.
    if (uri == null || !uri.isAbsolute || uri.host.isEmpty) {
      throw const ConfigException(
        'API_ORIGIN must be an absolute URL such as https://hris.example',
      );
    }
    if (uri.scheme != 'http' && uri.scheme != 'https') {
      throw const ConfigException('API_ORIGIN must use http or https');
    }
    if (uri.path.isNotEmpty || uri.hasQuery || uri.hasFragment || uri.userInfo.isNotEmpty) {
      throw const ConfigException(
        'API_ORIGIN must contain only scheme, host, and port, without a trailing slash',
      );
    }
    if (isRelease && uri.scheme != 'https') {
      throw const ConfigException('API_ORIGIN must use https in release builds');
    }
    return AppConfig(apiOrigin: uri);
  }
}

final class ConfigException implements Exception {
  const ConfigException(this.message);

  final String message;

  @override
  String toString() => 'ConfigException: $message';
}
