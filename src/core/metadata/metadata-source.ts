import { MetadataConfig } from '../core-config.js'
import { resolvePath } from '../exists.js'
import { Metadata } from './metadata.js'

export interface AlbumCandidate {
  id: string
  name: string
  artists?: string[]
  thumbnailUrl?: string
}

export interface MetadataFetchOptions {
  cover?: Buffer
  downloadCover?: boolean
}

export interface MetadataSearchOptions {
  includeThumbnails: boolean
}

export abstract class MetadataSource {
  declare config: MetadataConfig
  static readonly MaxSearchCount = 20
  /** @deprecated 请使用 {@link MetadataSource.search}. */
  abstract resolveAlbumName(albumName: string): Promise<string[] | string>
  /** @deprecated 请使用 {@link MetadataSource.getMetadataById}. */
  getMetadata(id: string, options: MetadataFetchOptions = {}) {
    return this.getMetadataById(id, options)
  }
  abstract search(query: string, options?: MetadataSearchOptions): Promise<AlbumCandidate[]>
  abstract getMetadataById(id: string, options?: MetadataFetchOptions): Promise<Metadata[]>
}

export abstract class SearchableSource extends MetadataSource {
  abstract readonly id: string
  abstract readonly name: string
}

export abstract class LocalSource extends MetadataSource {
  resolveAlbumName(path: string) {
    return resolvePath(path)
  }

  async search(localSource: string) {
    const path = await resolvePath(localSource)
    return [{ id: path, name: path }]
  }
}
