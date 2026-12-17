import {
  computed,
  inject,
  onBeforeUnmount,
  onMounted,
  provide,
  shallowRef,
  type ComputedRef,
  type InjectionKey,
} from 'vue'

export interface PageCommands {
  canDrop?: () => boolean
  openDirectory?: (directories?: string[]) => boolean | Promise<void>
  refresh?: (() => boolean) | (() => void | Promise<void>)
  focusSearch?: (() => boolean) | (() => void)
}

interface PageCommandRegistry {
  canDrop: ComputedRef<boolean>
  register(commands: PageCommands): () => void
  run(command: 'openDirectory' | 'refresh' | 'focusSearch', directories?: string[]): boolean
}

const pageCommandRegistryKey: InjectionKey<PageCommandRegistry> = Symbol('page-command-registry')

export const providePageCommandRegistry = (): PageCommandRegistry => {
  const current = shallowRef<PageCommands>({})
  const canDrop = computed(() => Boolean(current.value.canDrop?.()))
  const registry: PageCommandRegistry = {
    canDrop,
    register(commands) {
      current.value = commands
      return () => {
        if (current.value === commands) {
          current.value = {}
        }
      }
    },
    run(command, directories) {
      const handler = current.value[command]
      if (!handler) {
        return false
      }
      return handler(directories) !== false
    },
  }
  provide(pageCommandRegistryKey, registry)
  return registry
}

export const usePageCommandRegistry = () => inject(pageCommandRegistryKey) as PageCommandRegistry

export const usePageCommands = (commands: PageCommands) => {
  const registry = usePageCommandRegistry()
  let unregister: (() => void) | undefined
  onMounted(() => {
    unregister = registry.register(commands)
  })
  onBeforeUnmount(() => unregister?.())
}
