package domain

// Client описывает в моей бизнес-модели "кого" мы прогнозируем
type Client struct {
	ID string
}

// ProductID описывает в моей бизнес модели "что" мы прогнозируем
type ProductID int

const (
	Product1 ProductID = 1
	Product2 ProductID = 2
	Product3 ProductID = 3
	Product4 ProductID = 4
)

// Factor описывает инсайт для одного продукта
type Factor struct {
	Name   string
	Value  float64
	Weight float64
}

// Insight описывает "почему" у клиента именно такая вероятность
type Insight struct {
	ProductID ProductID
	Factors   []Factor
}

// ProductScore описывает оценку одного продукта
type ProductScore struct {
	ProductID ProductID
	Score     float64
}

type Month string

// Prediction описывает предсказание на месяц для клиента
type Prediction struct {
	Client       Client
	Month        Month
	Scores       []ProductScore
	Insights     map[ProductID]Insight
	ModelVersion string
}
