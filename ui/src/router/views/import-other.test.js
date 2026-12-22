import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { Button, Field, Select, createOruga } from '@oruga-ui/oruga-next'
import axios from 'axios'
import { toastError, toastSuccess } from '@utils/notify'
import i18n, { applyUserLanguage } from '@src/i18n'
import ImportOther from './import-other.vue'

vi.mock('axios', () => ({ default: { defaults: { headers: { common: {} } }, get: vi.fn(), post: vi.fn() } }))
vi.mock('@utils/notify', () => ({ toastError: vi.fn(), toastSuccess: vi.fn() }))

const fixture = (name) => {
  const bytes = readFileSync(join(import.meta.dirname, '../../utils/fixtures', name))
  return new File([bytes], name.split('/').pop())
}

async function mountPage() {
  const wrapper = mount(ImportOther, {
    global: {
      plugins: [createPinia(), i18n, createOruga({}, [Button, Field, Select])],
      stubs: { Layout: { template: '<div><slot /></div>' } },
      mocks: { $router: { push: vi.fn() } },
    },
  })
  await flushPromises()
  return wrapper
}

describe('import from LubeLogger and May', () => {
  beforeEach(() => {
    applyUserLanguage('en')
    vi.resetAllMocks()
  })

  it('asks the category of files of records, and posts what it read', async () => {
    const wrapper = await mountPage()
    wrapper.vm.choose({
      target: {
        files: [
          fixture('lubelogger/gas-en-US.csv'),
          fixture('lubelogger/service-en-US.csv'),
          fixture('lubelogger/odometer-en-US.csv'),
        ],
      },
    })
    await vi.waitFor(() => expect(wrapper.vm.fileKinds).toEqual(['fuel', 'records', 'other']))
    await flushPromises()
    const visible = wrapper
      .findAll('.o-field')
      .filter((f) => f.text().startsWith('Category') && !f.attributes('style')?.includes('none'))
    expect(visible.map((f) => f.text())).toEqual([expect.stringContaining('service-en-US.csv')])

    await visible[0].find('select').setValue('repair')
    await vi.waitFor(() =>
      expect(wrapper.vm.content.expenses.map((e) => e.category)).toEqual(['repair', 'repair', 'repair']),
    )
    expect(wrapper.vm.content.data).toHaveLength(5)

    axios.post.mockResolvedValue({})
    wrapper.vm.vehicleId = 'v1'
    wrapper.vm.importData()
    await flushPromises()
    const [url, body] = axios.post.mock.calls[0]
    expect(url).toBe('/api/import/generic')
    expect(body).toMatchObject({ vehicleId: 'v1', data: wrapper.vm.content.data })
    expect(body.expenses).toHaveLength(3)
    expect(toastSuccess).toHaveBeenCalled()
    expect(toastError).not.toHaveBeenCalled()
  })

  it('reads a May full backup ZIP', async () => {
    const wrapper = await mountPage()
    wrapper.vm.source = 'may'
    await flushPromises()
    wrapper.vm.choose({ target: { files: [fixture('may/may_full_backup_20250412_101500.zip')] } })
    await vi.waitFor(() => expect(wrapper.vm.content.data).toHaveLength(5))
    expect(wrapper.vm.error).toBe('')
    wrapper.vm.mayVehicleIndex = 1
    await vi.waitFor(() => expect(wrapper.vm.content.data.map((d) => d.fuelUnit)).toEqual([4, 4, 4, 4]))
  })
})
