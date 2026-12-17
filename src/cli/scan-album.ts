import type { Dirent } from 'fs'
import { readFile, readdir } from 'fs/promises'
import { extname, resolve } from 'path'

const collator = new Intl.Collator('en', { numeric: true })

const compareEntries = (left: Dirent, right: Dirent) =>
  Number(/^\d/.test(right.name)) - Number(/^\d/.test(left.name)) ||
  collator.compare(left.name, right.name) ||
  Buffer.compare(Buffer.from(left.name), Buffer.from(right.name))

export async function scanAlbum(directory: string, formats: Record<string, unknown>) {
  const audioFiles = (folder: string, entries: Dirent[]) =>
    entries
      .filter(entry => entry.isFile() && Object.hasOwn(formats, extname(entry.name).toLowerCase()))
      .map(entry => resolve(folder, entry.name))

  const entries = (await readdir(directory, { withFileTypes: true })).sort(compareEntries)
  const findFile = (pattern: RegExp) => {
    const file = entries.find(entry => entry.isFile() && pattern.test(entry.name))
    return file && resolve(directory, file.name)
  }
  const discs = entries.filter(entry => entry.isDirectory() && /^disc /i.test(entry.name))
  const discFiles = await Promise.all(
    discs.map(async disc => {
      const folder = resolve(directory, disc.name)
      const tracks = await readdir(folder, { withFileTypes: true })
      return audioFiles(folder, tracks.sort(compareEntries))
    }),
  )
  return {
    audioFiles: [...audioFiles(directory, entries), ...discFiles.flat()],
    coverPath: findFile(/^cover\.(jpg|jpeg|jpe|png)$/i),
    metadataPath: findFile(/^metadata\.jsonc?$/i),
  }
}

export async function readLocalCover(path: string) {
  const buffer = await readFile(path)
  const { default: imageType } = await import('image-type')
  const type = imageType(buffer)
  if (type?.mime !== 'image/jpeg' && type?.mime !== 'image/png') {
    throw new Error(`本地封面仅支持 JPEG 或 PNG: ${path}`)
  }
  return buffer
}
