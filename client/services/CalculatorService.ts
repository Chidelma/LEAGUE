import type { FileChoice } from '/models/FileChoice.ts'
import type { OperationChoice } from '/models/OperationChoice.ts'

@Service
export default class CalculatorService {
  private static readonly MAXIMUM_BYTES = 60000

  @Needs
  readonly uploadService!: UploadService

  private files: File[] = []
  operation = 'echo'
  rows: string[][] = []
  problem = ''

  choose(event: FileChoice): void {
    this.clear()
    this.files = event.target.files
  }

  select(event: OperationChoice): void {
    this.clear()
    this.operation = event.target.value
  }

  async run(): Promise<void> {
    this.clear()
    await this.report(async () => {
      const text = await this.uploadService.send(this.operation, this.small(this.chosen()))
      this.rows = text.split('\n').map((line) => line.split(','))
    })
  }

  private clear(): void {
    this.rows = []
    this.problem = ''
  }

  private chosen(): File {
    const [file] = this.files
    if (!file) {
      throw new Error('Choose a CSV file first.')
    }
    return file
  }

  private small(file: File): File {
    if (file.size > CalculatorService.MAXIMUM_BYTES) {
      throw new Error('The file is too large. The limit is 60,000 bytes.')
    }
    return file
  }

  private async report(action: () => Promise<void>): Promise<void> {
    try {
      await action()
    } catch (error) {
      this.problem = (error as Error).message
    }
  }
}
