import type { Ora } from 'ora'

import { log } from '../core/debug.js'
import { localJson } from '../core/metadata/local-json/local-json.js'
import type { AlbumCandidate } from '../core/metadata/metadata-source.js'
import type { Metadata } from '../core/metadata/metadata.js'
import { sourceMappings } from '../core/metadata/source-mappings.js'
import { readline } from '../core/readline.js'
import { setAlbumOptions, type RuntimeOptions } from './album-options.js'
import { readLocalCover, scanAlbum } from './scan-album.js'
import { createFiles, writeMetadataToFile } from './tagger-files.js'

export class CliTagger {
  constructor(
    private spinner: Ora,
    private options: RuntimeOptions,
  ) {}

  async run(album: string) {
    try {
      await this.tagAlbum(album)
    } catch (error) {
      if (!(error instanceof Error)) {
        throw error
      }
      this.spinner.fail(`错误: ${error.message}`)
      if (!this.options.batch) {
        process.exitCode = 1
      }
    }
  }

  private async tagAlbum(album: string) {
    const { writerMappings } = await import('../core/writer/writer-mappings.js')
    const { workingDir, source, metadata, batch } = this.options
    const { audioFiles, coverPath, metadataPath } = await scanAlbum(workingDir, writerMappings)
    const cover = coverPath ? await readLocalCover(coverPath) : undefined
    if (metadataPath) {
      const tracks = await localJson.getMetadataById(metadataPath, { cover })
      await this.writeAlbum(tracks, audioFiles, tracks[0]?.album ?? album)
      return
    }

    const provider = sourceMappings[source]
    if (!provider) {
      throw new Error(`未找到与'${source}'相关联的数据源.`)
    }
    provider.config = metadata
    this.spinner.start('搜索中')
    const candidates = await provider.search(album, { includeThumbnails: false })
    const selected = await this.selectCandidate(album, candidates)
    if (!selected) {
      return
    }
    this.spinner.start(batch ? '下载专辑信息中' : `下载专辑信息中: ${selected.name}`)
    const tracks = await provider.getMetadataById(selected.id, { cover })
    await this.writeAlbum(tracks, audioFiles, selected.name, source)
  }

  private async selectCandidate(album: string, candidates: AlbumCandidate[]) {
    const normalizeName = (name: string) => name.normalize('NFKC').toLowerCase().trim()
    if (
      candidates.length === 1 &&
      (!this.options.interactive || normalizeName(candidates[0].name) === normalizeName(album))
    ) {
      return candidates[0]
    }
    if (!this.options.interactive) {
      this.spinner.fail('未找到匹配专辑或有多个搜索结果')
      return
    }
    if (candidates.length === 0) {
      this.spinner.fail('未找到匹配专辑, 且没有搜索结果, 请尝试使用更准确的专辑名称.')
      return
    }
    this.spinner.fail('未找到匹配专辑, 以下是搜索结果:')
    console.log(
      candidates
        .map(
          (it, index) =>
            `${String(index + 1)}\t${it.name}${it.artists?.length ? ` (${it.artists.join(' / ')})` : ''}`,
        )
        .join('\n'),
    )
    const answer = await readline('输入序号可选择相应条目, 或输入其他任意字符取消本次操作: ')
    if (answer === undefined) {
      return
    }
    const index = parseInt(answer)
    if (isNaN(index) || index < 1 || index > candidates.length) {
      return
    }

    return candidates[index - 1]
  }

  private async writeAlbum(
    tracks: Metadata[],
    audioFiles: string[],
    album: string,
    source?: string,
  ) {
    const { workingDir, metadata, cover, batch, defaultSource, albumName } = this.options
    log('final metadata', tracks)
    this.spinner.text = '创建文件中'
    const targetFiles = await createFiles(tracks, audioFiles)
    this.spinner.text = '写入专辑信息中'
    await writeMetadataToFile(tracks, targetFiles, workingDir, metadata, cover)
    if (source) {
      await setAlbumOptions(workingDir, {
        source: source === defaultSource ? undefined : source,
        ...(album !== albumName ? { defaultAlbumHint: album } : {}),
      })
    }
    this.spinner.succeed(batch ? '成功写入了专辑信息' : `成功写入了专辑信息: ${album}`)
  }
}
