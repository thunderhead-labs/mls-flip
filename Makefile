compile_soldity:
	echo "Compiling solidity..."
	solcjs --include-path ./contracts/ --abi --bin --overwrite -o ./contracts/build ./contracts/*.sol
	abigen --abi=./contracts/build/__contracts_ERC20_sol_Flip.abi --bin=./contracts/build/__contracts_ERC20_sol_Flip.bin --pkg=erc20 --out=./contracts/erc20/erc20.go
	abigen --abi=./contracts/build/__contracts_Burner_sol_Burner.abi --bin=./contracts/build/__contracts_Burner_sol_Burner.bin --pkg=burner --out=./contracts/burner/burner.go

run_tests:
	echo "Running tests..."
	go test -v ./...
