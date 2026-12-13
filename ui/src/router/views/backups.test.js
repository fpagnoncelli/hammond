import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, shallowMount } from '@vue/test-utils'
import axios from 'axios'
import { confirmDialog, toastError } from '@utils/notify'
import Backups from './backups.vue'

vi.mock('axios', () => ({ default: { get: vi.fn(), post: vi.fn(), delete: vi.fn() } }))
vi.mock('@utils/notify', () => ({ confirmDialog: vi.fn(), toastError: vi.fn(), toastSuccess: vi.fn() }))

const backup = { name: 'hammond_backup_2026.12.13_100000.tar.gz', kind: 'backup', size: 1536, createdAt: '2026-12-13T10:00:00' }

async function mountPage() {
  axios.get.mockResolvedValue({
    data: { backups: [backup], config: { folder: '/config/backups', scheduled: true, intervalHours: 48, keep: 5 } },
  })
  const wrapper = shallowMount(Backups, {
    props: { user: { token: 'tok' }, me: { dateFormat: 'dd/MM/yyyy' } },
    global: { mocks: { $t: (key) => key }, renderStubDefaultSlot: false },
  })
  await flushPromises()
  return wrapper
}

describe('backups page', () => {
  beforeEach(() => vi.clearAllMocks())

  it('formats dates with the user format, and sizes', async () => {
    const { vm } = await mountPage()
    expect(vm.formatDate(backup.createdAt)).toBe('13/12/2026 10:00')
    expect(vm.formatSize(backup.size)).toMatch(/^1[.,]5 KB$/)
    expect(vm.formatSize(0)).toBe('0 B')
  })

  it('restores only after the confirmation', async () => {
    const { vm } = await mountPage()
    axios.post.mockRejectedValueOnce({ message: '422', response: { data: { errors: { backup: 'damaged' } } } })
    vm.restore(backup)
    expect(axios.post).not.toHaveBeenCalled()
    await confirmDialog.mock.calls[0][0].onConfirm()
    expect(axios.post).toHaveBeenCalledWith(`/api/backups/${backup.name}/restore`)
    expect(toastError).toHaveBeenCalledWith('damaged')
    expect(vm.working).toBe('')
  })
})
