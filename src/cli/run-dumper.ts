import { resolveAlbum } from './album-options.js'
import { CliDumper } from './dumper.js'
import type { CliOptions } from './options.js'

export const dump = async (cli: CliOptions) => {
  if (cli.batch) {
    const { runBatchDump } = await import('./batch.js')
    return runBatchDump(cli.batch, cli.batchDepth, cli)
  }
  await new CliDumper(await resolveAlbum(process.cwd(), cli)).run()
}
