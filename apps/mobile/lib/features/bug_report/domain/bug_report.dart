/// Fields of the bug report form. Names match the API field names.
enum BugReportField { title, description }

/// What happened when the app tried to send a bug report.
sealed class CreateBugReportResult {
  const CreateBugReportResult();
}

final class BugReportCreated extends CreateBugReportResult {
  const BugReportCreated(this.id);

  final String id;
}

final class BugReportInvalid extends CreateBugReportResult {
  const BugReportInvalid(this.fieldErrors);

  /// A message the user can act on, per field that breaks a rule.
  final Map<BugReportField, String> fieldErrors;
}

/// The bug_report flag was switched off after the form was opened.
final class BugReportDisabled extends CreateBugReportResult {
  const BugReportDisabled();
}

final class BugReportFailed extends CreateBugReportResult {
  const BugReportFailed({required this.message, required this.requestId});

  final String message;
  final String? requestId;
}
