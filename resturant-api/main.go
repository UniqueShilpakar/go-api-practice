//homehandler -> request handle garni func
//http.handlefunc -> url ra func lai connect garni
//http.listerandserve() -> server start garni 

/*package main
import (
	"fmt"
	"net/http"
)
func homeHandler(w http.ResponseWriter, r *http.Request){
	fmt.Fprintln(w, "welcome to resturant api")
}
func main() {
	http.HandleFunc("/", homeHandler)
	fmt.Println("server running ay http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}/*

/*net/http	         Go package for HTTP
http.HandleFunc()	 Connects a URL path to a function
homeHandler	         Function that handles the request
http.ResponseWriter	 Used to send a response
*http.Request	     Contains information about the incoming request
ListenAndServe()	 Starts the HTTP server

In Roman Nepali:
- r = Client bata aayeko request.
- w = Client lai response pathaune tool.
- homeHandler = Request aayepachi execute hune function.
*/

package main
import (
	"fmt"
	"net/http"
)
func homeHandler(w http.ResponseWriter, r *http.Request){
	fmt.Println("HTTP Method: ", r.Method)
	fmt.Println("URL path: ", r.URL.Path)

	fmt.Fprintln(w, "welcome to resturant API")
}