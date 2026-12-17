import { readline } from '../core/readline.js'
import { resolveAlbum } from './album-options.js'
import type { CliOptions } from './options.js'

export const runTagger = async (cli: CliOptions) => {
  if (cli.batch) {
    const { runBatchTagger } = await import('./batch.js')
    return runBatchTagger(cli.batch, cli.batchDepth, cli)
  }
  const options = await resolveAlbum(process.cwd(), cli)
  const album = options.interactive
    ? await readline(`请输入专辑名称(${options.albumName}): `)
    : options.albumName
  if (album === undefined) {
    return
  }
  const { default: ora } = await import('ora')
  const spinner = ora({
    text: '搜索中',
    spinner: { interval: 500, frames: ['.  ', '.. ', '...'] },
  }).start()
  const { CliTagger } = await import('./tagger.js')
  await new CliTagger(spinner, options).run(album || options.albumName)
}
