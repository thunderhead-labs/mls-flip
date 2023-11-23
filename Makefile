compile_soldity:
	echo "Compiling solidity..."
	solcjs --include-path ./contracts/ --abi --bin --overwrite -o ./contracts/build ./contracts/*.sol
	# abigen --abi=./contracts/build/__contracts_ERC20_sol_Flip.abi --bin=./contracts/build/__contracts_ERC20_sol_Flip.bin --pkg=erc20 --out=./contracts/erc20/erc20.go
	# abigen --abi=./contracts/build/__contracts_Burner_sol_Burner.abi --bin=./contracts/build/__contracts_Burner_sol_Burner.bin --pkg=burner --out=./contracts/burner/burner.go
	abigen --abi ./stflip-contracts/abi/RebaserV1.json --bin ./stflip-contracts/abi/RebaserV1.bin --pkg rebaser --out ./contracts/rebaser/rebaser.go
	abigen --abi ./stflip-contracts/abi/ERC1967Proxy.json --bin ./stflip-contracts/abi/ERC1967Proxy.bin --pkg erc1967proxy --out ./contracts/erc1967proxy/erc1967proxy.go
	abigen --abi ./stflip-contracts/abi/OutputV1.json --bin ./stflip-contracts/abi/OutputV1.bin --pkg output --out ./contracts/output/output.go
	abigen --abi ./contracts/build/__contracts_TestRebaser_sol_Rebaser.abi --bin ./contracts/build/__contracts_TestRebaser_sol_Rebaser.bin --pkg testrebaser --out ./contracts/testrebaser/testrebaser.go
	abigen --abi ./contracts/build/__contracts_TestOutput_sol_Output.abi --bin ./contracts/build/__contracts_TestOutput_sol_Output.bin --pkg testoutput --out ./contracts/testoutput/testoutput.go
	abigen --abi ./contracts/gateway.abi --pkg gateway --out ./contracts/gateway/gateway.go

run_tests:
	go test -v ./types/test
