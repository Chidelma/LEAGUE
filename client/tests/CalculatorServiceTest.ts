@Test(CalculatorTestSetup, {"partition":"tests"})
export default class CalculatorServiceTest {
  @Fake
  matrixClient!: MatrixClient

  async testShowsTheAnswerOfTheChosenOperation(): Promise<void> {
    const calculator = this.calculator()
    calculator.choose({ target: { files: [new File(['1,2\n3,4'], 'matrix.csv')] } })
    await calculator.run()
    Assert.equals([['1', '2'], ['3', '4']], calculator.rows)
    calculator.select({ target: { value: 'sum' } })
    Assert.equals([], calculator.rows)
    await calculator.run()
    Assert.equals([['10']], calculator.rows)
  }

  async testShowsALargeAnswerAsText(): Promise<void> {
    const calculator = this.calculator()
    const content = Array(51).fill(Array(51).fill('1').join(',')).join('\n')
    calculator.choose({ target: { files: [new File([content], 'large.csv')] } })
    await calculator.run()
    Assert.equals([], calculator.rows)
    Assert.equals(content, calculator.text)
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
    this.matrixClient = {
      echo: async (matrix: MatrixText) => matrix.content,
      sum: async () => '10',
    } as unknown as MatrixClient
    return this.construct(CalculatorService)
  }
}
