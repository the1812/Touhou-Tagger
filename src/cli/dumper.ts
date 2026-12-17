import { log } from '../core/debug.js'
import { Metadata } from '../core/index.js'
import { simplifyMetadataInfo } from '../core/metadata/normalize/normalize.js'
import type { RuntimeOptions } from './album-options.js'
import { scanAlbum } from './scan-album.js'

const handleBufferStringify = (key: string, value: unknown) => {
  const buffer = value as { type?: string; data?: number[] } | null
  if (buffer?.type === 'Buffer') {
    return `<Buffer length=${String(buffer.data?.length ?? 0)}>`
  }
  return value
}
const dumpCover = async (directory: string, metadatas: Metadata[]) => {
  const { writeFileSync } = await import('fs')
  const { resolve } = await import('path')
  const metadata = metadatas.find(m => m.coverImage)
  const cover = metadata?.coverImage
  if (!cover) {
    return
  }
  const { default: imageType } = await import('image-type')
  const type = imageType(cover)
  if (!type) {
    return
  }
  const coverFilename = resolve(directory, `cover.${type.ext}`)
  log('cover file', coverFilename)
  writeFileSync(coverFilename, cover)
}

export class CliDumper {
  constructor(private options: RuntimeOptions) {}

  async run() {
    const { workingDir } = this.options
    const { extname, resolve } = await import('path')
    const { writeFileSync, readFileSync } = await import('fs')
    const { readerMappings } = await import('../core/reader/reader-mappings.js')
    const { audioFiles: files } = await scanAlbum(workingDir, readerMappings)
    log(files)
    if (files.length === 0) {
      console.log('没有找到能够提取的音乐文件')
      return
    }
    const results: { metadata: Metadata; rawTag: unknown }[] = await Promise.all(
      files.map(async file => {
        const type = extname(file).toLowerCase()
        const reader = readerMappings[type]
        reader.config = this.options.metadata
        const buffer = readFileSync(file)
        const rawTag = await reader.readRaw(buffer)
        const metadata = await reader.read(rawTag)
        return {
          rawTag,
          metadata,
        }
      }),
    )

    const metadatas = results.map(it => it.metadata)
    const rawTags = results.map(it => it.rawTag)
    await simplifyMetadataInfo({
      metadatas,
    })
    writeFileSync(
      resolve(workingDir, 'metadata.json'),
      JSON.stringify(
        metadatas.map(({ coverImage, ...restParts }) => {
          return restParts
        }),
        undefined,
        2,
      ),
    )
    if (this.options.debug) {
      writeFileSync(
        resolve(workingDir, 'metadata.debug.json'),
        JSON.stringify(rawTags, handleBufferStringify, 2),
      )
    }
    if (this.options.cover) {
      await dumpCover(workingDir, metadatas)
    }
  }
}
