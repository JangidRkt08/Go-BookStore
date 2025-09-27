package utils

import (
	"encoding/json"
	// "io"
	"io/ioutil"
	"net/http"
)

func ParseBody(r *http.Request, x interface{}){

	// -----> if err == nil proceed further to unmarshal the data <-----
	if body, err := ioutil.ReadAll(r.Body); err == nil{   
	
		// ----> return immediately if there is an error otherwidse store the data in x <-----
		if err := json.Unmarshal([]byte(body), x); err !=nil{  
			return
		}
	}
}



