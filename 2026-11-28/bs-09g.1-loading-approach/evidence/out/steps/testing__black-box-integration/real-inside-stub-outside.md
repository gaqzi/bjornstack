# Black Box Integration Testing, step real-inside-stub-outside
TENET: Don't Fly Blind

2. Run real internal components, stub everything outside the service
   boundary. The service's database, cache, sidecar workers, and
   background processors run for real. Other services, third-party APIs,
   and managed infrastructure are stubbed or replaced with local
   equivalents. The line: if it deploys as part of this service, it's
   real; if it's across a service boundary, it's stubbed.
   - Good: real if it deploys with this service; such as the
     service's own database and workers running for real, or a queue
     replaced by a local equivalent like localstack.
   - Bad: the suite needs another service running because the same
     team owns it, though it deploys separately.
