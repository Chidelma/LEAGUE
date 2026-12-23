import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import { join } from 'node:path'
import RunningApp from '../support/RunningApp'

const samplePath = join(import.meta.dir, '../../matrix.csv')
const operations = ['echo', 'invert', 'flatten', 'sum', 'multiply']
let app: RunningApp

const send = (operation: string, form: FormData) => fetch(`${app.address}/${operation}`, { method: 'POST', body: form })

const upload = (operation: string, content: string, name = 'matrix.csv') => {
  const form = new FormData()
  form.append('file', new File([content], name, { type: 'text/csv' }))
  return send(operation, form)
}

const sendText = (operation: string, content: string) =>
  fetch(`${app.address}/${operation}`, {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ content }),
  })

beforeAll(async () => {
  app = await RunningApp.start(18476)
}, 120000)

afterAll(async () => {
  await app?.stop()
})

describe('matrix routes', () => {
  test.each([
    ['echo', '1,2,3\n4,5,6\n7,8,9'],
    ['invert', '1,4,7\n2,5,8\n3,6,9'],
    ['flatten', '1,2,3,4,5,6,7,8,9'],
    ['sum', '45'],
    ['multiply', '362880'],
  ])('%s answers the curl command of the README', async (operation, expected) => {
    const command = ['curl', '-s', '-F', `file=@${samplePath}`, `${app.address}/${operation}`]
    expect(await new Response(Bun.spawn(command).stdout).text()).toBe(expected)
  })

  test('every route takes the JSON body of the page', async () => {
    const content = '1,2\n3,4'
    const expected = [content, '1,3\n2,4', '1,2,3,4', '10', '24']
    for (const [index, operation] of operations.entries()) {
      const answer = await sendText(operation, content)
      expect(await answer.json()).toBe(expected[index])
    }
    const refused = await sendText('sum', '1,2\n3')
    expect(refused.status).toBe(400)
    expect(await refused.json()).toEqual({ message: 'error parsing CSV: line 2 does not have the same number of values as line 1' })
  })

  test('accepts other sizes, line ends and spaces', async () => {
    expect(await (await upload('echo', '1')).text()).toBe('1')
    expect(await (await upload('echo', '1, 2\r\n3 ,4\r\n')).text()).toBe('1,2\n3,4')
  })

  test('gives exact large results', async () => {
    const answer = await upload('multiply', '9223372036854775807,2\n1,1')
    expect(await answer.text()).toBe('18446744073709551614')
  })

  test.each([
    ['not square', '1,2,3\n4,5,6', 'invalid matrix: matrix must be square: got 2 rows and 3 columns\n'],
    ['uneven', '1,2\n3', 'error parsing CSV: line 2 does not have the same number of values as line 1\n'],
    ['not a number', '1,2\na,4', 'invalid matrix: invalid integer at position [1,0]: a\n'],
    ['empty', '', 'invalid matrix: empty matrix\n'],
  ])('every route refuses a matrix that is %s', async (_name, content, message) => {
    for (const operation of operations) {
      const answer = await upload(operation, content)
      expect(answer.status).toBe(400)
      expect(await answer.text()).toBe(message)
    }
  })

  test('every route refuses a request without a file', async () => {
    for (const operation of operations) {
      const answer = await fetch(`${app.address}/${operation}`, { method: 'POST', body: '1' })
      expect(answer.status).toBe(400)
      expect(await answer.text()).toContain('error reading file')
    }
  })

  test('every route refuses an upload that is too large', async () => {
    for (const operation of operations) {
      const answer = await upload(operation, '1'.repeat(70000))
      expect(answer.status).toBe(413)
      expect(await answer.text()).toBe('the upload is too large: the limit is 65536 bytes\n')
    }
  })

  test('never opens a path that the client sends', async () => {
    expect(await (await upload('echo', '7', samplePath)).text()).toBe('7')
    const form = new FormData()
    form.append('file', samplePath)
    const answer = await send('echo', form)
    expect(answer.status).toBe(400)
    expect(await answer.text()).not.toContain('1,2,3')
  })
})
