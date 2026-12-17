import { basename, resolve } from 'path'

interface SpecialFormat {
  regex: RegExp
  resolve: (match: RegExpMatchArray) => string
}
const specialFormats: SpecialFormat[] = [
  {
    regex: /^\d{4}\.\d{2}\.\d{2} \[.+?\] (.+?)( \[.+?\])?$/,
    resolve: match => match[1],
  },
  {
    regex: /^\d{4}\.\d{2}\.\d{2} (.+?)( \[.+?\])?$/,
    resolve: match => match[1],
  },
  {
    regex: /^(.+?) \[.+?\]$/,
    resolve: match => match[1],
  },
]
export const getDefaultAlbumName = (workingDir: string) => {
  const currentFolder = basename(resolve(workingDir))
  for (const format of specialFormats) {
    const match = currentFolder.match(format.regex)
    if (match) {
      return format.resolve(match)
    }
  }
  return currentFolder
}
