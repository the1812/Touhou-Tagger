import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'fs'
import { homedir } from 'os'
import { dirname, join } from 'path'

import type { LyricConfig, MetadataConfig } from '../core/core-config.js'

export interface StoredSettings extends Omit<MetadataConfig, 'lyric' | 'userAgent'> {
  source: string
  lyricEnabled: boolean
  lyric: LyricConfig
}

export const legacyFilePath = join(homedir(), '.thtag.json')
export const filePath = (() => {
  switch (process.platform) {
    case 'win32':
      return join(
        process.env.APPDATA ?? join(homedir(), 'AppData', 'Roaming'),
        'Touhou Tagger',
        'config.json',
      )
    case 'darwin':
      return join(homedir(), 'Library', 'Application Support', 'Touhou Tagger', 'config.json')
    default:
      return join(
        process.env.XDG_CONFIG_HOME ?? join(homedir(), '.config'),
        'touhou-tagger',
        'config.json',
      )
  }
})()
export const loadConfigFile = () => {
  const configPath = existsSync(filePath) ? filePath : legacyFilePath
  if (!existsSync(configPath)) {
    return null
  }
  return JSON.parse(readFileSync(configPath, { encoding: 'utf8' })) as Partial<StoredSettings>
}
export const saveConfigFile = (settings: StoredSettings) => {
  mkdirSync(dirname(filePath), { recursive: true })
  writeFileSync(filePath, JSON.stringify(settings, undefined, 2))
}
