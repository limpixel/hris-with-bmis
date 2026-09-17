import 'package:flutter_test/flutter_test.dart';
import 'package:hris_mobile/core/config/app_config.dart';

void main() {
  group('AppConfig.parse rejects API_ORIGIN', () {
    void expectRejected(String apiOrigin, {bool isRelease = false}) {
      expect(
        () => AppConfig.parse(apiOrigin: apiOrigin, isRelease: isRelease),
        throwsA(
          isA<ConfigException>().having(
            (error) => error.message,
            'message',
            contains('API_ORIGIN'),
          ),
        ),
      );
    }

    test('when it is empty', () => expectRejected(''));

    test('when it is not an absolute URL', () => expectRejected('localhost:8080'));

    test('when it has no host', () => expectRejected('http://'));

    test('when its scheme is not http or https', () => expectRejected('ftp://10.0.2.2:8080'));

    test('when it has a path', () => expectRejected('http://10.0.2.2:8080/api'));

    test('when it has a trailing slash', () => expectRejected('http://10.0.2.2:8080/'));

    test('when it has a query', () => expectRejected('http://10.0.2.2:8080?debug=1'));

    test('when it has a fragment', () => expectRejected('http://10.0.2.2:8080#top'));

    test('when it carries credentials', () => expectRejected('http://user:secret@10.0.2.2:8080'));

    test('when it uses http in a release build', () {
      expectRejected('http://hris.example', isRelease: true);
    });
  });

  group('AppConfig.parse accepts API_ORIGIN', () {
    test('with http in a debug build', () {
      final config = AppConfig.parse(apiOrigin: 'http://10.0.2.2:8080', isRelease: false);

      expect(config.apiOrigin, Uri.parse('http://10.0.2.2:8080'));
    });

    test('with https in a release build', () {
      final config = AppConfig.parse(apiOrigin: 'https://hris.example', isRelease: true);

      expect(config.apiOrigin, Uri.parse('https://hris.example'));
    });
  });

  test('does not echo the rejected value, which may carry credentials', () {
    expect(
      () => AppConfig.parse(apiOrigin: 'http://user:secret@10.0.2.2:8080', isRelease: false),
      throwsA(
        isA<ConfigException>().having(
          (error) => error.message,
          'message',
          isNot(contains('secret')),
        ),
      ),
    );
  });
}
