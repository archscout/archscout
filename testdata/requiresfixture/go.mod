module example.com/requiresfixture

go 1.25.0

require example.com/money v0.0.0

require example.com/clock v0.0.0 // indirect

replace (
	example.com/clock => ./clock
	example.com/money => ./money
)
