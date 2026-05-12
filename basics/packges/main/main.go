package main

import (
	jsonUtil "p_2/packges/jsonutils"
	log "p_2/packges/logutils"
)

func main() {
	out := jsonUtil.StringToJson("{\"transactionId:192652-ADKDN-DJ72\"}")
	log.Log(out, '>', '<')
}
