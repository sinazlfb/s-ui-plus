import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { reactive } from 'vue'
import { i18n } from '@/locales'
import type { Endpoint } from '@/types/endpoints'
import Tailscale from './Tailscale.vue'

const t = (key: string) => i18n.global.t('types.ts.' + key)

const mountForm = (options: Record<string, unknown>) => {
  const data = reactive<Record<string, unknown>>({ type: 'tailscale', ...options })
  const wrapper = mount(Tailscale, {
    props: { data: data as unknown as Endpoint },
    global: { plugins: [i18n] },
  })
  const switchEl = (label: string) =>
    wrapper.findAll('[role="switch"]').find(el => el.attributes('aria-label') === label)
  return { data, wrapper, switchEl }
}

describe('Tailscale endpoint form', () => {
  it('offers advertise_exit_node without advertise_routes', () => {
    expect(mountForm({}).switchEl(t('advExitNode'))).toBeUndefined()
    const { wrapper, switchEl } = mountForm({ advertise_exit_node: true })
    expect(switchEl(t('advExitNode'))!.attributes('aria-checked')).toBe('true')
    expect(wrapper.text()).not.toContain(t('advRoutes'))
  })

  it.each([
    [{ advertise_exit_node: true, exit_node: 'node-a' }, true],
    [{ advertise_exit_node: true, exit_node: '' }, false],
    [{ advertise_exit_node: true }, false],
    [{ exit_node: 'node-a' }, false],
  ])('warns about the exit node conflict: %j', (options, warns) => {
    const { wrapper } = mountForm(options)
    expect(wrapper.text().includes(t('exitNodeConflict'))).toBe(warns)
  })

  it('stores a cleared listen port as 0 and a typed one as a number', async () => {
    const { data, wrapper } = mountForm({ listen_port: 41641 })
    const input = wrapper.find('input[type="number"]')
    await input.setValue('')
    expect(data.listen_port).toBe(0)
    await input.setValue('5000')
    expect(data.listen_port).toBe(5000)
  })

  it.each([[true], [{ enabled: true }]])('edits ssh_server given as %j', (ssh_server) => {
    const { data, switchEl } = mountForm({ ssh_server })
    switchEl('SSH: ' + t('ssh.disable_sftp'))!.trigger('click')
    expect(data.ssh_server).toEqual({ enabled: true, disable_sftp: true })
  })

  it('hides the ssh restrictions when the server is off', () => {
    const { switchEl } = mountForm({ ssh_server: false })
    expect(switchEl('SSH: ' + t('ssh.disable_sftp'))).toBeUndefined()
  })
})
