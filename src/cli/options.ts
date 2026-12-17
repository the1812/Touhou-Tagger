import yargs from 'yargs'
import { hideBin } from 'yargs/helpers'

import { DefaultMetadataSeparator } from '../core/core-config.js'
import { sourceMappings } from '../core/metadata/source-mappings.js'
import { thbWiki } from '../core/metadata/thb-wiki/thb-wiki.js'
import { loadConfigFile, type StoredSettings } from './config-file.js'

const stored = loadConfigFile()
export const defaultSource = stored?.source || thbWiki.id

export const createCliOptionsParser = (argv = hideBin(process.argv)) => {
  return yargs(argv)
    .scriptName('thtag')
    .parserConfiguration({
      'short-option-groups': false,
    })
    .option('cover', {
      alias: 'c',
      type: 'boolean',
      default: false,
      description: '是否将封面保存为独立文件',
    })
    .option('debug', {
      alias: 'd',
      type: 'boolean',
      default: false,
      description: '是否启用调试模式, 输出更杂碎的日志',
    })
    .option('batch', {
      alias: 'b',
      type: 'string',
      description: '是否使用批量模式, 参数为开始批量运行的路径',
    })
    .option('batch-depth', {
      alias: 'bd',
      type: 'number',
      default: 1,
      description: '指定批量模式的文件夹层级',
    })
    .option('comment-language', {
      type: 'string',
      default: stored?.commentLanguage ?? 'eng',
      description: '自定义 ID3 Tag 注释的语言 (ISO-639-2)',
    })
    .option('cover-compress-size', {
      alias: 'ccs',
      type: 'number',
      default: stored?.coverCompressSize ?? 0,
      description: '封面达到指定的大小 (MB) 时, 自动进行压缩 (只影响嵌入文件的封面)',
    })
    .option('cover-compress-resolution', {
      alias: 'ccr',
      type: 'number',
      default: stored?.coverCompressResolution ?? 0,
      description: '压缩封面时的最大边长, 超过时会进行缩放',
    })
    .option('source', {
      alias: 's',
      type: 'string',
      default: defaultSource,
      choices: Object.keys(sourceMappings),
      description: '设置数据源',
    })
    .option('lyric', {
      alias: 'l',
      type: 'boolean',
      default: false,
      description: '是否启用歌词写入 (会增加运行时间)',
    })
    .option('lyric-type', {
      alias: 'lt',
      type: 'string',
      default: stored?.lyric?.type ?? 'original',
      choices: ['original', 'translated', 'mixed'],
      description: '歌词类型, 可以选择原文/译文/混合模式',
    })
    .option('lyric-output', {
      alias: 'lo',
      type: 'string',
      default: stored?.lyric?.output ?? 'metadata',
      choices: ['metadata', 'lrc'],
      description: '歌词输出方式, 可以选择写入歌曲元数据或者保存为 lrc 文件',
    })
    .option('lyric-cache-size', {
      alias: 'lcs',
      type: 'number',
      default: stored?.lyric?.maxCacheSize ?? 16,
      description: '下载歌词时的最大缓存数量',
    })
    .option('translation-separator', {
      alias: 'ts',
      type: 'string',
      default: stored?.lyric?.translationSeparator ?? ' // ',
      description: '指定混合歌词模式下, 使用的分隔符',
    })
    .option('lyric-time', {
      type: 'boolean',
      default: stored?.lyric?.time ?? true,
      description: '是否启用歌词时轴',
    })
    .option('separator', {
      type: 'string',
      default: stored?.separator ?? DefaultMetadataSeparator,
      description: '指定 mp3 元数据的分隔符',
    })
    .option('timeout', {
      type: 'number',
      default: stored?.timeout ?? 30,
      description: '单次 HTTP 请求的超时时间（秒）',
    })
    .option('retry', {
      type: 'number',
      default: stored?.retry ?? 3,
      description: 'HTTP 请求失败后的重试次数（0 表示不重试）',
    })
    .option('interactive', {
      alias: 'i',
      type: 'boolean',
      default: true,
      description: '是否允许交互',
    })
}

export const readCliOptions = () => createCliOptionsParser().parseSync()
export type CliOptions = ReturnType<typeof readCliOptions>

export const metadataFromOptions = (options: CliOptions) => {
  if (!Number.isSafeInteger(options.retry) || options.retry < 0) {
    throw new Error('重试次数必须是非负整数')
  }
  return {
    lyric: {
      type: options.lyricType,
      output: options.lyricOutput,
      time: options.lyricTime,
      translationSeparator: options.translationSeparator,
      maxCacheSize: options.lyricCacheSize,
    },
    commentLanguage: options.commentLanguage,
    coverCompressSize: options.coverCompressSize,
    coverCompressResolution: options.coverCompressResolution,
    separator: options.separator,
    timeout: options.timeout,
    retry: options.retry,
  }
}

export const settingsFromOptions = (options: CliOptions): StoredSettings => {
  const metadata = metadataFromOptions(options)
  return {
    ...stored,
    ...metadata,
    source: options.source,
    lyricEnabled: stored?.lyricEnabled ?? false,
    lyric: { ...stored?.lyric, ...metadata.lyric },
  }
}
