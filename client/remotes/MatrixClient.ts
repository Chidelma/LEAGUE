import type { MatrixText } from '/models/MatrixText.ts'

@HTTPClient
export default class MatrixClient {
  @PostRequest("/echo")
  async echo(@RequestBody matrix: MatrixText): Promise<string | void> {}

  @PostRequest("/invert")
  async invert(@RequestBody matrix: MatrixText): Promise<string | void> {}

  @PostRequest("/flatten")
  async flatten(@RequestBody matrix: MatrixText): Promise<string | void> {}

  @PostRequest("/sum")
  async sum(@RequestBody matrix: MatrixText): Promise<string | void> {}

  @PostRequest("/multiply")
  async multiply(@RequestBody matrix: MatrixText): Promise<string | void> {}
}
