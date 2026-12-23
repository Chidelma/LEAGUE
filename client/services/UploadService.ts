@Service
export default class UploadService {
  async send(operation: string, file: File): Promise<string> {
    const answer = await fetch(`/${operation}`, { method: 'POST', body: this.form(file) })
    return this.accept(answer.ok, await answer.text())
  }

  private form(file: File): FormData {
    const form = new FormData()
    form.append('file', file)
    return form
  }

  private accept(ok: boolean, text: string): string {
    if (!ok) {
      throw new Error(text.trim())
    }
    return text
  }
}
