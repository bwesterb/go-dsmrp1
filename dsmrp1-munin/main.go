package main

// Munin plugin for electricity and gas data provided by the dsmrp1d daemon.

// TODO allow configuration of dsmrp1d host

import (
	"encoding/json"
	"fmt"
	"github.com/bwesterb/go-dsmrp1"
	"io/ioutil"
	"log"
	"net/http"
	"os"
)

func main() {
	var url string = "http://localhost:1121"
	if len(os.Args) == 1 {
		var telegram *dsmrp1.Telegram
		resp, err := http.Get(url)
		if err != nil {
			log.Fatalf("Could not connect to dsmrp1d at %s", url)
		}
		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			log.Fatalf("Failed to read response: %v", err)
		}
		err = json.Unmarshal(body, &telegram)
		if err != nil {
			log.Fatalf("Failed to parse telegram %v", err)
		}
		if telegram == nil {
			log.Fatal("No data, yet")
		}

		e := telegram.Electricity

		kWh := e.KWh + e.KWhLow - e.KWhOut - e.KWhOutLow
		// A meter without a (paired) gas meter has no gas readings.
		gas := "U"
		if g := telegram.Gas; g != nil {
			gas = fmt.Sprint(int64(g.LastRecord.Value * 1000))
		}

		// Per phase (DSMR 5): power drawn minus returned, and voltage, as
		// the meter reports them at this moment. U if it doesn't.
		var power, volts [3]string
		for i := range power {
			power[i], volts[i] = "U", "U"
		}
		phase := func(i int, w, wOut float32, v *float32) {
			power[i] = fmt.Sprintf("%.0f", w-wOut)
			if v != nil {
				volts[i] = fmt.Sprintf("%.1f", *v)
			}
		}
		if e.L1Voltage != nil {
			phase(0, e.L1Power, e.L1PowerOut, e.L1Voltage)
		}
		if m := telegram.MultiphaseElectricity; m != nil && m.L2Voltage != nil {
			phase(1, m.L2Power, m.L2PowerOut, m.L2Voltage)
			phase(2, m.L3Power, m.L3PowerOut, m.L3Voltage)
		}

		fmt.Println("multigraph p1_kWh")
		fmt.Printf("kWh.value %d\n", int64(kWh*1000*60*60))
		for i := range power {
			fmt.Printf("l%d.value %s\n", i+1, power[i])
		}
		fmt.Println("")
		fmt.Println("multigraph p1_voltage")
		for i := range volts {
			fmt.Printf("l%d.value %s\n", i+1, volts[i])
		}
		fmt.Println("")
		fmt.Println("multigraph p1_dm3")
		fmt.Printf("dm3.value %s\n", gas)
		return
	}

	if os.Args[1] == "config" {
		fmt.Println("multigraph p1_kWh")
		fmt.Println("graph_title Electricity usage")
		fmt.Println("graph_vlabel Watt")
		fmt.Println("graph_category P1")
		fmt.Println("kWh.label Watt")
		fmt.Println("kWh.type DERIVE")
		fmt.Println("kWh.min 0") // a new meter starts at 0
		fmt.Println("graph_info Watt: the average over 5 minutes, from the meter's registers (drawn minus returned). L1-L3: drawn minus returned per phase, at the moment munin asked (DSMR 5).")
		for i := 1; i <= 3; i++ {
			fmt.Printf("l%d.label L%d (at that moment)\nl%d.draw LINE1\n", i, i, i)
		}
		fmt.Println("")
		fmt.Println("multigraph p1_voltage")
		fmt.Println("graph_title Mains voltage")
		fmt.Println("graph_vlabel V")
		fmt.Println("graph_category P1")
		fmt.Println("graph_args --alt-autoscale")
		fmt.Println("graph_info Per phase, at the moment munin asked (DSMR 5). The norm (EN 50160) is 230 V +/- 10 %; PV inverters switch off above 253 V.")
		for i := 1; i <= 3; i++ {
			fmt.Printf("l%d.label L%d\nl%d.warning 207:253\n", i, i, i)
		}
		fmt.Println("")
		fmt.Println("multigraph p1_dm3")
		fmt.Println("graph_title gas usage")
		fmt.Println("graph_vlabel dm3/h")
		fmt.Println("graph_period hour")
		fmt.Println("graph_category P1")
		fmt.Println("dm3.label dm3/h")
		fmt.Println("dm3.type DERIVE")
		fmt.Println("dm3.min 0")
		return
	}

	if os.Args[1] == "autoconf" {
		fmt.Println("yes")
		return
	}

	os.Exit(-1)
}
