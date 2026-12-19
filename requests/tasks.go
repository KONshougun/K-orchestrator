package tasks

type GenerateReportTask struct {
	UserId int    `json:"user_id"`
	Data   string `json:"data"`
}

func (t *GenerateReportTask) Task() TaskType {
	return GenerateReport
}
func (t *GenerateReportTask) Payload() {

}
