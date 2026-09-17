import '../../../core/http/api_client.dart';
import '../../../core/http/api_result.dart';
import '../domain/bug_report.dart';

Future<CreateBugReportResult> createBugReport(
  ApiClient client, {
  required String title,
  required String description,
}) async {
  final result = await client.postJson('/v1/bug-reports', {
    'title': title,
    'description': description,
    'platform': 'mobile',
  }, _decodeId);

  switch (result) {
    case ApiSuccess(:final data):
      return BugReportCreated(data);
    case ApiFailure(:final error) when error.code == 'FEATURE_DISABLED':
      return const BugReportDisabled();
    case ApiFailure(:final error):
      if (error.code == 'VALIDATION_FAILED') {
        final fieldErrors = <BugReportField, String>{};
        for (final detail in error.details) {
          final field = BugReportField.values.asNameMap()[detail.field];
          if (field != null) fieldErrors.putIfAbsent(field, () => _message(field, detail.code));
        }
        // Errors only on fields the user never typed, such as platform, are an app bug; show
        // them as a failure rather than a form with no visible error.
        if (fieldErrors.isNotEmpty) return BugReportInvalid(fieldErrors);
      }
      return BugReportFailed(message: error.message, requestId: error.requestId);
  }
}

// Mirrors CreateBugReportRequest in apps/api/openapi.yaml; the API decides, these only word the
// messages.
const _limits = {
  BugReportField.title: (label: 'Judul', min: 5, max: 120),
  BugReportField.description: (label: 'Deskripsi', min: 10, max: 5000),
};

String _message(BugReportField field, String code) {
  final (:label, :min, :max) = _limits[field]!;
  return switch (code) {
    'REQUIRED' => '$label wajib diisi.',
    'TOO_SHORT' => '$label minimal $min karakter.',
    'TOO_LONG' => '$label maksimal $max karakter.',
    'INVALID' => '$label berisi karakter yang tidak diizinkan.',
    _ => '$label tidak valid.',
  };
}

/// Decodes the `BugReport` schema into its id.
String _decodeId(Object? json) {
  if (json case {
    'id': final String id,
    'title': String _,
    'description': String _,
    'platform': 'web' || 'mobile',
    'created_at': String _,
  }) {
    return id;
  }
  throw const FormatException(
    'expected {"id", "title", "description", "platform", "created_at"} as strings',
  );
}
