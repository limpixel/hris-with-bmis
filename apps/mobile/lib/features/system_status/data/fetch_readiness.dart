import '../../../core/http/api_client.dart';
import '../../../core/http/api_result.dart';
import '../domain/readiness.dart';

Future<Readiness> fetchReadiness(ApiClient client) async {
  final result = await client.getJson('/readyz', _decodeDependencies);
  return switch (result) {
    ApiSuccess(:final data) => Ready(data),
    ApiFailure(:final error) when error.code == 'DEPENDENCY_UNAVAILABLE' => NotReady(
      failing: [for (final detail in error.details) detail.field],
      requestId: error.requestId,
    ),
    ApiFailure(:final error) => Unreachable(message: error.message, requestId: error.requestId),
  };
}

/// Decodes the `Readiness` schema into its dependency names, sorted.
List<String> _decodeDependencies(Object? json) {
  if (json case {
    'status': 'ok',
    'checks': Map<String, Object?> checks,
  } when checks.values.every((value) => value == 'ok')) {
    return checks.keys.toList()..sort();
  }
  throw const FormatException('expected {"status": "ok", "checks": {<name>: "ok"}}');
}
