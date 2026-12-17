import { getApi } from '../../../shared/api'
import { t } from '../../../shared/i18n'
import { notifications } from './notifications'

export const revealDirectory = async (directory: string) => {
  if (!directory) {
    return
  }
  try {
    await getApi().revealDirectory(directory)
  } catch (error) {
    notifications.error(t('notifications.revealDirectoryFailed'), error)
  }
}
