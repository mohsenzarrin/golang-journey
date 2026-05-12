package jsonutils

import log "p_2/packges/logutils"

func StringToJson(body string) string {
	log.Log("try to convert string to json", '{', '}')
	/// do something to convert string to json
	log.Log("string to json has completed", '{', '}')
	return body
}
