// force timezone to UTC to allow tests to work regardless of local timezone
// generally used by snapshots, but can affect specific tests
process.env.TZ = 'UTC';

module.exports = {
  // Jest configuration provided by Grafana scaffolding
  ...require('./.config/jest.config'),
  // The scaffolded setup polyfills MessageChannel from worker_threads, which
  // leaves a MessagePort open and stops Jest from exiting on its own.
  forceExit: true,
};
