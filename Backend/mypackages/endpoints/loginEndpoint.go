package endpoints

import (
	"encoding/json"
	"fmt"
	"image-processing-service/mypackages/helpers"

	"io"
	"net/http"
)

type loginStructure struct {
	Username string
	Password string
}

func LoginEndPoint(w http.ResponseWriter, r *http.Request) {
	SignUpCollection = helpers.CreateCollection("signup-data")
	fmt.Println("Login Endpoint hit...")

	if r.Method == http.MethodPost {

		body, err := io.ReadAll(r.Body)
		if err != nil {
			fmt.Println("Error in reading the body of loginEndpoint ...")
			return
		}
		defer r.Body.Close()
		var recievedbody loginStructure
		//Convert []byte to json
		jsonErr := json.Unmarshal(body, &recievedbody)
		if jsonErr != nil {
			fmt.Println("Error in the json Marshall ...", jsonErr)
		}

		loginResponse := helpers.CheckUserCredential(recievedbody.Username, recievedbody.Password)

		fmt.Fprintf(w, "%s", loginResponse)
		return

	}
}
