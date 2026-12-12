import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'

import MonitorCardGrid from '../MonitorCardGrid.vue'

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ t: (key: string) => key }) }
})

function item(id: number, provider: string, status: string) {
  return { id, provider, name: `m${id}`, primary_status: status } as never
}

describe('MonitorCardGrid provenance entry', () => {
  it('shows the provenance button only in the Anthropic group and opens the dialog', async () => {
    const wrapper = mount(MonitorCardGrid, {
      props: {
        items: [item(1, 'anthropic', 'operational'), item(2, 'anthropic', 'failed'), item(3, 'openai', 'operational')],
        window: '7d',
        countdownSeconds: 30,
        loading: false,
        detailCache: {},
      },
      global: {
        stubs: {
          MonitorCard: true,
          ProviderIcon: true,
          EmptyState: true,
          ProvenanceDialog: { props: ['show'], template: '<div data-testid="dialog-stub">{{ show }}</div>' },
        },
      },
    })

    const buttons = wrapper.findAll('[data-testid="open-provenance"]')
    expect(buttons).toHaveLength(1)
    expect(buttons[0].element.closest('section')?.textContent).toContain('channelStatus.groupIssues')
    expect(wrapper.get('[data-testid="dialog-stub"]').text()).toBe('false')

    await buttons[0].trigger('click')
    expect(wrapper.get('[data-testid="dialog-stub"]').text()).toBe('true')
  })
})
