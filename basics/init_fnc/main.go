package main

import (
	log "p_2/packges/logutils"
)

func init() {
	log.Log("init function has called", '{', '}')
}
func main() {
	log.Log("main function has called", '{', '}')
	log.Log("each package has own init function and it run one time", '{', '}')

}
