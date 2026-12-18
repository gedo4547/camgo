package actors

func NewTaskChannel() *TaskChannel {
	return &TaskChannel{
		pipelines: make([]func(item any) bool, 16),
	}
}

type TaskChannel struct {
	pipelines []func(item any) bool
}

// AddPipeline implements [TaskChannel].
func (t *TaskChannel) AddPipeline(task func(item any) bool) {
	t.pipelines = append(t.pipelines, task)
}

func (t *TaskChannel) Execute(input any) bool {
	for _, v := range t.pipelines {
		if v != nil {
			if v(input) {
				return true
			}
		}
	}
	return false
}
