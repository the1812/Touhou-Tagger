import { existsSync } from 'fs'
import { readFile, unlink, writeFile } from 'fs/promises'
import { resolve } from 'path'

import type { MetadataConfig } from '../core/core-config.js'
import { getDefaultAlbumName } from './default-album-name.js'
import { defaultSource, metadataFromOptions, type CliOptions } from './options.js'

export type AlbumOverrides = Partial<
  Pick<
    CliOptions,
    | 'source'
    | 'interactive'
    | 'cover'
    | 'lyric'
    | 'lyricType'
    | 'lyricOutput'
    | 'lyricTime'
    | 'lyricCacheSize'
    | 'translationSeparator'
    | 'commentLanguage'
    | 'coverCompressSize'
    | 'coverCompressResolution'
    | 'separator'
    | 'timeout'
    | 'retry'
  >
> & { defaultAlbumHint?: string }

export interface RuntimeOptions {
  workingDir: string
  albumName: string
  source: string
  defaultSource: string
  metadata: MetadataConfig
  interactive: boolean
  cover: boolean
  batch: boolean
  debug: boolean
}

const AlbumOptionsFileName = 'thtag.json'
const loadOverrides = async (workingDir: string): Promise<AlbumOverrides> => {
  const path = resolve(workingDir, AlbumOptionsFileName)
  if (!existsSync(path)) {
    return {}
  }
  return JSON.parse(await readFile(path, 'utf8')) as AlbumOverrides
}

export const resolveAlbum = async (
  workingDir: string,
  cli: CliOptions,
): Promise<RuntimeOptions> => {
  const album = await loadOverrides(workingDir)
  const options = { ...cli, ...album }
  const metadata = metadataFromOptions(options)
  return {
    workingDir,
    albumName: album.defaultAlbumHint || getDefaultAlbumName(workingDir),
    source: options.source,
    defaultSource,
    metadata: { ...metadata, lyric: options.lyric ? metadata.lyric : undefined },
    cover: options.cover,
    interactive: cli.interactive && options.interactive,
    batch: Boolean(cli.batch),
    debug: cli.debug,
  }
}

export const setAlbumOptions = async (
  workingDir: string,
  options: Pick<AlbumOverrides, 'source' | 'defaultAlbumHint'>,
) => {
  const albumOptionsPath = resolve(workingDir, AlbumOptionsFileName)
  const albumOptions = await loadOverrides(workingDir)
  const updated = { ...albumOptions, ...options }
  if (options.source === undefined) {
    delete updated.source
  }
  if (JSON.stringify(updated) === JSON.stringify(albumOptions)) {
    return
  }
  if (Object.keys(updated).length === 0) {
    await unlink(albumOptionsPath)
    return
  }
  await writeFile(albumOptionsPath, JSON.stringify(updated, undefined, 2))
}
