// Copyright 2026 The go-ethereum Authors
// This file is part of the go-ethereum library.
//
// The go-ethereum library is free software: you can redistribute it and/or modify
// it under the terms of the GNU Lesser General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// The go-ethereum library is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Lesser General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with the go-ethereum library. If not, see <http://www.gnu.org/licenses/>.

package deps_test

import (
	"io"
	"testing"

	"github.com/ethereum/go-ethereum/internal/jsre"
	"github.com/ethereum/go-ethereum/internal/jsre/deps"
)

func TestSyncingProgress(t *testing.T) {
	t.Parallel()

	re := jsre.New("", io.Discard)
	defer re.Stop(false)
	if err := re.Compile("bignumber.js", deps.BigNumberJS); err != nil {
		t.Fatal(err)
	}
	if err := re.Compile("web3.js", deps.Web3JS); err != nil {
		t.Fatal(err)
	}
	got, err := re.Run(`
		var Web3 = require("web3"), result;
		var web3 = new Web3({send: function (req) {
			return {jsonrpc: "2.0", id: req.id, result: result};
		}});
		result = {syncedAccessLists: "0x2", totalAccessLists: "0x10",
		          trieGenProgress: "0x12", trienodeIndexRemaining: "0xc"};
		var s = web3.eth.syncing;
		result = {startingBlock: "0x1"};
		var legacy = web3.eth.syncing;
		result = false;
		JSON.stringify([s.syncedAccessLists, s.totalAccessLists, s.trieGenProgress,
			s.trienodeIndexRemaining, s.syncedAccessLists < s.totalAccessLists,
			legacy.totalAccessLists === undefined, web3.eth.syncing]);
	`)
	if err != nil {
		t.Fatal(err)
	}
	if want := "[2,16,18,12,true,true,false]"; got.String() != want {
		t.Fatalf("sync progress: got %s, want %s", got, want)
	}
}
