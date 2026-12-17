import { readdir } from 'fs/promises'
import { join } from 'path'

import type { Options as OraOptions, Ora } from 'ora'

import { log } from '../core/debug.js'
import { resolveAlbum, type RuntimeOptions } from './album-options.js'
import { asyncFlatMap } from './helper.js'
import { readCliOptions, type CliOptions } from './options.js'

const readFolder = async (folder: string, depth: number): Promise<string[]> => {
  const currentSubFolders = (await readdir(folder, { withFileTypes: true }))
    .filter(dir => dir.isDirectory())
    .map(dir => join(folder, dir.name))
  if (depth <= 1) {
    return currentSubFolders
  }
  const allSubFolders = await asyncFlatMap(currentSubFolders, subFolder =>
    readFolder(subFolder, depth - 1),
  )
  return allSubFolders
}

const createBatchRun = async (config: {
  folder: string
  depth: number
  oraOptions: OraOptions
  cli: CliOptions
  onProcess: (options: RuntimeOptions, spinner: Ora) => Promise<void>
}) => {
  const { folder, depth, oraOptions, onProcess } = config
  const albums = await readFolder(folder, depth)
  const albumCount = albums.length
  const { default: ora } = await import('ora')
  for (let index = 0; index < albumCount; index++) {
    try {
      const options = await resolveAlbum(albums[index], config.cli)
      const spinner = ora(oraOptions).start()
      spinner.prefixText = `[${options.albumName}] (${String(index + 1)}/${String(albumCount)})`
      log(`start processing album #${String(index + 1)}`)
      await onProcess(options, spinner)
      log(`processed album #${String(index + 1)}`)
    } catch (error) {
      log('batch error:', (error as Error).message)
      continue
    }
  }
}

export const runBatchTagger = async (folder: string, depth: number, cli = readCliOptions()) => {
  const { CliTagger } = await import('./tagger.js')
  await createBatchRun({
    folder,
    depth,
    cli,
    oraOptions: {
      text: '搜索中',
      spinner: {
        interval: 500,
        frames: ['.  ', '.. ', '...'],
      },
    },
    onProcess: async (options, spinner) => {
      await new CliTagger(spinner, options).run(options.albumName)
    },
  })
}
export const runBatchDump = async (folder: string, depth: number, cli = readCliOptions()) => {
  const { CliDumper } = await import('./dumper.js')
  await createBatchRun({
    folder,
    depth,
    cli,
    oraOptions: {
      text: '提取中',
      spinner: {
        interval: 500,
        frames: ['.  ', '.. ', '...'],
      },
    },
    onProcess: async (options, spinner) => {
      await new CliDumper(options).run()
      spinner.stop()
    },
  })
}
