// @TestSetup
type MatrixTestSetup struct{}

func (MatrixTestSetup) Configure(execution *BehaviorExecution) (*BehaviorConfiguration, error) {
	return NewBehaviorConfiguration(), nil
}
