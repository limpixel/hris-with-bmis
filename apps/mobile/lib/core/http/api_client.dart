import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:http/http.dart' as http;

import 'api_result.dart';

/// Decodes a JSON value into [T], throwing [FormatException] when it does not match the contract.
typedef JsonDecoder<T> = T Function(Object? json);

final class ApiClient {
  ApiClient({required this._httpClient, required this._origin, this._timeout = defaultTimeout});

  static const defaultTimeout = Duration(seconds: 10);

  final http.Client _httpClient;
  final Uri _origin;
  final Duration _timeout;

  /// Sends `GET <origin>/api<path>`. [path] is the path key from `apps/api/openapi.yaml`.
  ///
  /// Returns [ApiFailure] for every failure the UI should show. Throws [ApiContractError] when a
  /// 2xx body does not match the contract, because that is a server bug.
  Future<ApiResult<T>> getJson<T>(String path, JsonDecoder<T> decode) => _send('GET', path, decode);

  /// Sends `POST <origin>/api<path>` with [body] encoded as JSON. Results and errors are handled
  /// exactly as in [getJson].
  Future<ApiResult<T>> postJson<T>(String path, Object? body, JsonDecoder<T> decode) =>
      _send('POST', path, decode, body: jsonEncode(body));

  Future<ApiResult<T>> _send<T>(
    String method,
    String path,
    JsonDecoder<T> decode, {
    String? body,
  }) async {
    final abort = Completer<void>();
    final timer = Timer(_timeout, abort.complete);
    final request = http.AbortableRequest(
      method,
      Uri.parse('$_origin/api$path'),
      abortTrigger: abort.future,
    )..headers['Accept'] = 'application/json';
    if (body != null) {
      request
        ..headers['Content-Type'] = 'application/json'
        ..body = body;
    }

    final http.Response response;
    try {
      response = await http.Response.fromStream(await _httpClient.send(request));
    } on http.ClientException {
      return ApiFailure(abort.isCompleted ? _timedOut : _unreachable);
    } on IOException {
      // IOClient wraps socket errors in ClientException but lets TLS errors through.
      return ApiFailure(_unreachable);
    } finally {
      timer.cancel();
    }

    final requestId = response.headers['x-request-id'];

    if (response.statusCode >= 200 && response.statusCode < 300) {
      try {
        return ApiSuccess(decode(jsonDecode(response.body)));
      } on FormatException catch (cause) {
        throw ApiContractError(path: path, requestId: requestId, cause: cause);
      }
    }

    if (_tryDecodeJson(response.body) case {'error': final Map<String, Object?> envelope}) {
      final details = _decodeDetails(envelope['details']);
      if (envelope case {
        'code': final String code,
        'message': final String message,
        'request_id': final String bodyRequestId,
      } when details != null) {
        return ApiFailure(
          ApiError(
            status: response.statusCode,
            code: code,
            message: message,
            details: details,
            requestId: bodyRequestId,
          ),
        );
      }
    }

    // Proxies and gateways answer with their own bodies when the API is down.
    return ApiFailure(
      ApiError(
        status: response.statusCode,
        code: ClientErrorCodes.unexpectedResponse,
        message: 'The server returned an unexpected response',
        requestId: requestId,
      ),
    );
  }
}

const _timedOut = ApiError(
  status: 0,
  code: ClientErrorCodes.timeout,
  message: 'The server took too long to respond',
);

const _unreachable = ApiError(
  status: 0,
  code: ClientErrorCodes.network,
  message: 'Could not reach the server',
);

Object? _tryDecodeJson(String body) {
  try {
    return jsonDecode(body);
  } on FormatException {
    return null;
  }
}

/// Returns null when `details` is present but malformed.
List<ApiErrorDetail>? _decodeDetails(Object? details) {
  if (details == null) return const [];
  if (details is! List<Object?>) return null;
  final decoded = <ApiErrorDetail>[];
  for (final detail in details) {
    if (detail case {'field': final String field, 'code': final String code}) {
      decoded.add(ApiErrorDetail(field: field, code: code));
    } else {
      return null;
    }
  }
  return decoded;
}
