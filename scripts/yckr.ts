import YckrCommand from './YckrCommand'

const child = Bun.spawn(YckrCommand.of(process.argv.slice(2)), { stdio: ['inherit', 'inherit', 'inherit'] })
process.on('SIGTERM', () => child.kill())
process.on('SIGINT', () => child.kill('SIGINT'))
process.exit(await child.exited)
