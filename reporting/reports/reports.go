package reports

type IReport interface {
	Generate() string
}

type SalesReport struct{}

func (s SalesReport) Generate() string {
	return "Sales Report: [ID:1,Amount:100,Date:2025-11-01];[ID:2,Amount:250,Date:2025-11-02];[ID:3,Amount:75,Date:2025-11-03]"
}

type UserReport struct{}

func (u UserReport) Generate() string {
	return "User Report: [ID:101,Name:Alice,Active:true];[ID:102,Name:Bob,Active:false];[ID:103,Name:Charlie,Active:true]"
}
