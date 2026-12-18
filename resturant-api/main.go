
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



/*package main
import (
	"fmt"
	"net/http"
)
func homeHandler(w http.ResponseWriter, r *http.Request){
	fmt.Println("HTTP Method: ", r.Method)
	fmt.Println("URL path: ", r.URL.Path)

	fmt.Fprintln(w, "welcome to resturant API")
	fmt.Fprintln(w,"your request method is: ", r.Method)
	fmt.Fprintln(w, "your request url path is", r.URL.Path)
}
func main() {
	http.HandleFunc("/", homeHandler)
	fmt.Println("surver running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}*/


//home and foods api
/*package main 
import(
	"fmt"
	"net/http"
)
//this is home apo
func homeHandler(w http.ResponseWriter, r *http.Request){
	fmt.Fprintln(w, "welcome")
}
//food api
func foodHandler(w http.ResponseWriter, r *http.Request){
	if r.Method == http.MethodGet{
		fmt.Fprintln(w, "Momo")
		fmt.Fprintln(w, "Pizza")
		fmt.Fprintf(w, "Burger")
	}
}
func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/foods", foodHandler)
	fmt.Println("server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
*/

//practice question

/*package main
import(
	"fmt"
	"net/http"
)

func foodHandler(w http.ResponseWriter, r *http.Request){
	fmt.Fprintln(w, "momo, pizza, burgur")
}
func main() {
	http.HandleFunc("/foods", foodHandler)
	fmt.Println("server is running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}*/

//get and post included
/*package main
import (
	"fmt"
	"net/http"
)
func foodHandler(w http.ResponseWriter, r *http.Request){
	if r.Method == http.MethodGet{
		fmt.Fprintln(w, "abcdef")
	}
	if r.Method == http.MethodPost{
		fmt.Fprintln(w, "new food created")
	}
}
func main() {
	http.HandleFunc("/", foodHandler)
	fmt.Println("server is running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}*/

