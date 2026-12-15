<template>
  <div class="mb-12 grid items-start gap-3 md:grid-cols-3">
    <details
      v-for="guide in guides"
      :key="guide.key"
      class="group rounded-xl border border-gray-200/50 bg-white/80 shadow-sm dark:border-dark-700/50 dark:bg-dark-800/80"
    >
      <summary
        class="flex cursor-pointer list-none items-center gap-3 rounded-xl p-4 text-left hover:bg-gray-50 dark:hover:bg-dark-700/50 [&::-webkit-details-marker]:hidden"
      >
        <Icon :name="guide.icon" size="sm" class="shrink-0 text-primary-500" aria-hidden="true" />
        <span class="min-w-0 flex-1">
          <span class="block text-sm font-semibold text-gray-900 dark:text-white">
            {{ t('home.guides.' + guide.key + '.title') }}
          </span>
          <span class="mt-1 block text-xs text-gray-600 dark:text-dark-300">
            {{ t('home.guides.' + guide.key + '.summary') }}
          </span>
        </span>
        <Icon
          name="chevronDown"
          size="sm"
          class="shrink-0 text-gray-500 transition-transform group-open:rotate-180 dark:text-dark-400"
          aria-hidden="true"
        />
      </summary>
      <div class="space-y-3 border-t border-gray-200/50 p-4 text-left text-sm leading-relaxed text-gray-600 dark:border-dark-700/50 dark:text-dark-300">
        <p>{{ t('home.guides.' + guide.key + '.instructions') }}</p>
        <p v-if="guide.key === 'codex'">{{ t('home.guides.codex.modelTip') }}</p>
        <RouterLink
          v-if="guide.key !== 'community'"
          to="/keys"
          class="inline-flex rounded-md text-sm font-medium text-primary-700 underline-offset-4 hover:underline dark:text-primary-400"
        >
          {{ t('home.guides.openKeys') }}
        </RouterLink>
      </div>
    </details>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'

const { t } = useI18n()

const guides = [
  { key: 'codex', icon: 'terminal' },
  { key: 'ccSwitch', icon: 'upload' },
  { key: 'community', icon: 'users' },
] as const
</script>
