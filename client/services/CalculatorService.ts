import type { FileChoice } from '/models/FileChoice.ts'
import type { MatrixText } from '/models/MatrixText.ts'
import type { OperationChoice } from '/models/OperationChoice.ts'
import type { Problem } from '/models/Problem.ts'

@Service
export default class CalculatorService {
  private static readonly MAXIMUM_BYTES = 60000
  private static readonly MAXIMUM_CELLS = 2500

  @Needs
  readonly matrixClient!: MatrixClient

  private files: File[] = []
  operation = 'echo'
  rows: string[][] = []
  text = ''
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
      const content = await this.small(this.chosen()).text()
      this.show(String(await this.calculate({ content })))
    })
  }

  private calculate(matrix: MatrixText): Promise<unknown> {
    const operations: Record<string, () => Promise<unknown>> = {
      echo: () => this.matrixClient.echo(matrix),
      invert: () => this.matrixClient.invert(matrix),
      flatten: () => this.matrixClient.flatten(matrix),
      sum: () => this.matrixClient.sum(matrix),
      multiply: () => this.matrixClient.multiply(matrix),
    }
    return operations[this.operation]()
  }

  private show(text: string): void {
    const rows = text.split('\n').map((line) => line.split(','))
    const large = rows.flat().length > CalculatorService.MAXIMUM_CELLS
    const shown = large ? { rows: [], text } : { rows, text: '' }
    this.rows = shown.rows
    this.text = shown.text
  }

  private clear(): void {
    this.rows = []
    this.text = ''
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
      const { message } = { message: (error as Error).message, ...Behaviors.errorBody<Problem>(error) }
      this.problem = message
    }
  }
}
