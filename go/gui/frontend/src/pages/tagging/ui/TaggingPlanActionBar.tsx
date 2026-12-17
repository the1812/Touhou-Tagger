import { Play, RefreshCw } from '@lucide/vue'
import Button from 'primevue/button'
import { defineComponent } from 'vue'
import { Translation } from 'vue-i18n'

import { useWorkspaceStore } from '../../../features/workspace'
import { t } from '../../../shared/i18n'
import { useDelayedBusy } from '../../../shared/lib'
import { PageActionBar } from '../../../shared/ui'

export const TaggingPlanActionBar = defineComponent({
  name: 'TaggingPlanActionBar',
  setup() {
    const workspace = useWorkspaceStore()
    const showSpinner = useDelayedBusy(() => workspace.isWriting)

    return () => {
      const { plan } = workspace
      const currentPlan = plan.current
      if (!currentPlan) {
        return null
      }
      const { stale } = plan
      const idleAction = stale ? 'tagging.rescan' : 'common.start'
      const cannotExecute = !stale && !plan.canExecute
      return (
        <PageActionBar
          v-slots={{
            status: () => (
              <>
                <Translation
                  keypath="tagging.plan.writeFiles"
                  scope="global"
                  v-slots={{
                    count: () => (
                      <div class="inline text-color">{currentPlan.options.writeFiles}</div>
                    ),
                  }}
                />
                {currentPlan.options.saveCover &&
                  (workspace.summary?.localCover.exists
                    ? t('tagging.plan.overwriteCoverSuffix')
                    : t('tagging.plan.saveOriginalCoverSuffix'))}
              </>
            ),
            secondaryAction: () =>
              !workspace.summary?.hasMetadataJson && (
                <Button
                  label={t('common.previous')}
                  severity="secondary"
                  text
                  disabled={workspace.isBusy || stale}
                  onClick={() => void workspace.backToSearch()}
                />
              ),
            action: () => (
              <div
                class="inline-flex"
                v-tooltip={{
                  value: t('tagging.plan.blockingIssues', {
                    count: plan.blockingIssues.length,
                  }),
                  disabled: stale || plan.blockingIssues.length === 0,
                }}
              >
                <Button
                  class="min-w-28"
                  label={t(workspace.isWriting ? 'operation.writing' : idleAction)}
                  loading={showSpinner.value}
                  disabled={workspace.isBusy || cannotExecute}
                  onClick={() =>
                    void (stale ? workspace.scan(workspace.directory) : plan.execute())
                  }
                >
                  {{ icon: () => (stale ? <RefreshCw /> : <Play />) }}
                </Button>
              </div>
            ),
          }}
        />
      )
    }
  },
})
