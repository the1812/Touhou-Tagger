import { discogs } from './discogs/discogs.js'
import { doujinMeta } from './doujin-meta/doujin-meta.js'
import { localJson } from './local-json/local-json.js'
import { type MetadataSource, SearchableSource } from './metadata-source.js'
import { musicBrainz } from './musicbrainz/musicbrainz.js'
import { thbWiki } from './thb-wiki/thb-wiki.js'

const sources: MetadataSource[] = [thbWiki, doujinMeta, musicBrainz, discogs, localJson]

export const sourceMappings: Partial<Record<string, MetadataSource>> = Object.fromEntries(
  sources.filter(source => source instanceof SearchableSource).map(source => [source.id, source]),
)
