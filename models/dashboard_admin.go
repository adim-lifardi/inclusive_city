package models

type SurveyStat struct {
	SurveyID int
	Title    string
	Count    int
}

type ChartData struct {
	Labels []string  `json:"labels"`
	Data   []float64 `json:"data"`
}
