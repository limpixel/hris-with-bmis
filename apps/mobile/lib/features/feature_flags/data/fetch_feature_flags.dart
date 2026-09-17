import '../../../core/http/api_client.dart';
import '../../../core/http/api_result.dart';
import '../domain/feature_flags.dart';

/// Returns [FeatureFlags.allOff] for every failure the API reports, because hiding a feature is
/// the safe choice when its state is unknown. Throws [ApiContractError] like other fetches.
Future<FeatureFlags> fetchFeatureFlags(ApiClient client) async {
  final result = await client.getJson('/v1/feature-flags', _decodeFeatureFlags);
  return switch (result) {
    ApiSuccess(:final data) => data,
    ApiFailure() => FeatureFlags.allOff,
  };
}

/// Decodes the `FeatureFlags` schema. Flags this app does not know are ignored.
FeatureFlags _decodeFeatureFlags(Object? json) {
  if (json case {'flags': {'bug_report': final bool bugReport}}) {
    return FeatureFlags(bugReport: bugReport);
  }
  throw const FormatException('expected {"flags": {"bug_report": <bool>}}');
}
