module bmmc-maelstrom

go 1.27.5

require (
	github.com/jepsen-io/maelstrom/demo/go v0.0.0-20260710121306-480a8197026d
	github.com/rstefan1/bimodal-multicast v0.0.0
)

replace github.com/rstefan1/bimodal-multicast v0.0.0 => ../../
