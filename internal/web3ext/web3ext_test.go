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

package web3ext

import (
	"io"
	"testing"

	"github.com/ethereum/go-ethereum/internal/jsre"
	"github.com/ethereum/go-ethereum/internal/jsre/deps"
)

// TestOptionalArguments checks the request sent by each extension. The
// web3.js input formatter list also determines how many arguments survive.
func TestOptionalArguments(t *testing.T) {
	t.Parallel()

	re := jsre.New("", io.Discard)
	defer re.Stop(false)
	if err := re.Compile("bignumber.js", deps.BigNumberJS); err != nil {
		t.Fatal(err)
	}
	if err := re.Compile("web3.js", deps.Web3JS); err != nil {
		t.Fatal(err)
	}
	if _, err := re.Run(`var console = {log: function () {}}, Web3 = require("web3"), web3 = new Web3();`); err != nil {
		t.Fatal(err)
	}
	for _, module := range []string{"eth", "debug"} {
		if err := re.Compile(module+".js", Modules[module]); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		call string
		want string
	}{
		{`eth.createAccessList.request({}, 10, {"0x0000000000000000000000000000000000000001": {balance: "0x1"}})`, `[{},"0xa",{"0x0000000000000000000000000000000000000001":{"balance":"0x1"}}]`},
		{`eth.createAccessList.request({}, "latest")`, `[{},"latest",null]`},
		{`debug.traceBadBlock.request("0x01", {tracer: "callTracer"})`, `["0x01",{"tracer":"callTracer"}]`},
		{`debug.traceBadBlock.request("0x01")`, `["0x01",null]`},
	} {
		got, err := re.Run("JSON.stringify(web3." + tc.call + ".params)")
		if err != nil {
			t.Fatal(err)
		}
		if got.String() != tc.want {
			t.Errorf("%s: got %s, want %s", tc.call, got, tc.want)
		}
	}
}
