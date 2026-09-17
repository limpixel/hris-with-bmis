/// Outcome of an API call that the UI is expected to handle.
sealed class ApiResult<T> {
  const ApiResult();
}

final class ApiSuccess<T> extends ApiResult<T> {
  const ApiSuccess(this.data);

  final T data;
}

final class ApiFailure<T> extends ApiResult<T> {
  const ApiFailure(this.error);

  final ApiError error;
}

/// Mirrors the API error envelope, plus the errors produced by the client itself.
final class ApiError {
  const ApiError({
    required this.status,
    required this.code,
    required this.message,
    this.details = const [],
    this.requestId,
  });

  /// 0 when no HTTP response was received.
  final int status;

  /// Stable, machine-readable code. Branch on this, never on [message].
  final String code;

  final String message;
  final List<ApiErrorDetail> details;
  final String? requestId;
}

final class ApiErrorDetail {
  const ApiErrorDetail({required this.field, required this.code});

  final String field;
  final String code;
}

/// Error codes produced by this client rather than by the API. Same values as the web client.
abstract final class ClientErrorCodes {
  static const timeout = 'CLIENT_TIMEOUT';
  static const network = 'CLIENT_NETWORK';
  static const unexpectedResponse = 'CLIENT_UNEXPECTED_RESPONSE';
}

/// A 2xx response whose body does not match the contract: a server bug, not a user-facing state.
final class ApiContractError extends Error {
  ApiContractError({required this.path, required this.requestId, required this.cause});

  final String path;
  final String? requestId;
  final FormatException cause;

  @override
  String toString() =>
      'ApiContractError: response from $path does not match the API contract '
      '(request ID: ${requestId ?? 'none'}): ${cause.message}';
}
