/// What the status screen shows about the API.
sealed class Readiness {
  const Readiness();
}

final class Ready extends Readiness {
  const Ready(this.dependencies);

  final List<String> dependencies;
}

final class Unreachable extends Readiness {
  const Unreachable({required this.message, required this.requestId});

  final String message;
  final String? requestId;
}
