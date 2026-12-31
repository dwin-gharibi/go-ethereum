// Copyright 2026 The go-ethereum Authors
// This file is part of go-ethereum.
//
// go-ethereum is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// go-ethereum is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with go-ethereum. If not, see <http://www.gnu.org/licenses/>.

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestInspectHistorySlotZero(t *testing.T) {
	t.Parallel()

	const (
		address = "0x1000000000000000000000000000000000000000"
		genesis = `{
			"alloc": {
				"0x1000000000000000000000000000000000000000": {
					"balance": "0x1",
					"storage": {
						"0x0000000000000000000000000000000000000000000000000000000000000000": "0x0000000000000000000000000000000000000000000000000000000000001234"
					}
				}
			},
			"difficulty": "0x20000",
			"gasLimit": "0x2fefd8",
			"config": {
				"terminalTotalDifficulty": 0
			}
		}`
	)
	datadir := t.TempDir()
	file := filepath.Join(datadir, "genesis.json")
	if err := os.WriteFile(file, []byte(genesis), 0600); err != nil {
		t.Fatal(err)
	}
	runGeth(t, "--datadir", datadir, "--state.scheme", "path", "init", file).WaitExit()

	geth := runGeth(t, "--networkid", "1337", "--syncmode=full", "--cache", "16",
		"--datadir", datadir, "--maxpeers", "0", "--port", "0", "--authrpc.port", "0",
		"--nodiscover", "--nat", "none", "--ipcdisable",
		"--exec", "eth.blockNumber", "console")
	geth.Output()
	geth.WaitExit()

	for _, tt := range []struct {
		args []string
		want string
	}{
		{args: []string{address}, want: "Account history:"},
		{args: []string{address, common.Hash{}.Hex()}, want: "Storage history:"},
	} {
		geth := runGeth(t, append([]string{"--datadir", datadir, "db", "inspect-history"}, tt.args...)...)
		output := string(geth.Output())
		geth.WaitExit()
		if status := geth.ExitStatus(); status != 0 {
			t.Fatalf("inspect-history %v failed with exit status %d: %s", tt.args, status, geth.StderrText())
		}
		if !strings.HasPrefix(output, tt.want) {
			t.Errorf("wrong output of inspect-history %v: have %q, want prefix %q", tt.args, output, tt.want)
		}
	}
}
