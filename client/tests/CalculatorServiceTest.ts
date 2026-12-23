@Test(CalculatorTestSetup, {"partition":"tests"})
export default class CalculatorServiceTest {
  @Fake
  uploadService!: UploadService

  async testShowsTheAnswerOfTheChosenOperation(): Promise<void> {
    const calculator = this.calculator()
    calculator.choose({ target: { files: [new File(['1,2\n3,4'], 'matrix.csv')] } })
    await calculator.run()
    Assert.equals([['echo', 'matrix.csv'], ['3', '4']], calculator.rows)
    calculator.select({ target: { value: 'sum' } })
    Assert.equals([], calculator.rows)
    await calculator.run()
    Assert.equals([['sum', 'matrix.csv'], ['3', '4']], calculator.rows)
  }

  async testAsksForAFile(): Promise<void> {
    const calculator = this.calculator()
    await calculator.run()
    Assert.equals('Choose a CSV file first.', calculator.problem)
  }

  async testRefusesALargeFile(): Promise<void> {
    const calculator = this.calculator()
    calculator.choose({ target: { files: [new File(['1'.repeat(60001)], 'large.csv')] } })
    await calculator.run()
    Assert.equals('The file is too large. The limit is 60,000 bytes.', calculator.problem)
  }

  private calculator(): CalculatorService {
    this.uploadService = {
      send: async (operation: string, file: File) => `${operation},${file.name}\n3,4`,
    } as unknown as UploadService
    return this.construct(CalculatorService)
  }
}
