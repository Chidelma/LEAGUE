import RunningApp from './RunningApp'

const app = await RunningApp.start(18477)
const stop = async () => {
  await app.stop()
  process.exit(0)
}
process.on('SIGTERM', stop)
process.on('SIGINT', stop)
