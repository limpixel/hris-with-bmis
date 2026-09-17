import 'dart:convert';

import 'package:http/http.dart' as http;

import 'api_result.dart';

/// Decodes a JSON value into [T], throwing [FormatException] when it does not match the contract.
typedef JsonDecoder<T> = T Function(Object? json);

final class ApiClient {
  ApiClient({required this._httpClient, required this._origin});

  final http.Client _httpClient;
  final Uri _origin;

  /// Sends `GET <origin>/api<path>`. [path] is the path key from `apps/api/openapi.yaml`.
  Future<ApiResult<T>> getJson<T>(String path, JsonDecoder<T> decode) async {
    final response = await _httpClient.get(
      Uri.parse('$_origin/api$path'),
      headers: {'Accept': 'application/json'},
    );
    final requestId = response.headers['x-request-id'];

    if (response.statusCode >= 200 && response.statusCode < 300) {
      try {
        return ApiSuccess(decode(jsonDecode(response.body)));
      } on FormatException catch (cause) {
        throw ApiContractError(path: path, requestId: requestId, cause: cause);
      }
    }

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
