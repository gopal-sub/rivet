package types


type Job struct{
	JobType string `json:jobtype`
}

func (j *Job) Validate() error{

	if j.JobType == ""{
		return INVALIDTYPE
	}
	return nil
}


