#!/usr/bin/env node
import { log, setDebug } from '../core/debug.js'
import { saveConfigFile } from './config-file.js'
import { createCliOptionsParser, settingsFromOptions, type CliOptions } from './options.js'

const applyOptions = (options: CliOptions) => {
  if (options.debug) {
    console.log('Node.js version:', process.version)
  }
  setDebug(options.debug)

  log(options)
  saveConfigFile(settingsFromOptions(options))
}

const parser = createCliOptionsParser()
  .middleware(argv => {
    applyOptions(argv as CliOptions)
  })
  .command(['tag', '*'], '为音乐文件写入元数据', {}, async argv => {
    const { runTagger } = await import('./run-tagger.js')
    await runTagger(argv as CliOptions)
  })
  .command('dump', '从音乐文件提取元数据', {}, async argv => {
    const { dump } = await import('./run-dumper.js')
    await dump(argv as CliOptions)
  })

await parser.parseAsync()
