/// Which features the API has switched on.
///
/// The app only uses this to hide entry points. The API enforces every flag, so a stale value
/// never lets a disabled feature run.
final class FeatureFlags {
  const FeatureFlags({required this.bugReport});

  /// Used whenever the API cannot say which features are on.
  static const allOff = FeatureFlags(bugReport: false);

  final bool bugReport;
}
