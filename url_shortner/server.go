package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

var databaseURL string

const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
const domain="shorter.ly"

type URLRequest struct {
	URL string `json:"url"`
}
type URLResponse struct {
    ShortURL string `json:"short_url"`
}


func health_check(w http.ResponseWriter, r *http.Request){
	fmt.Fprintf(w,"i'm allright no body worry about mee!!")
}

func encoder_b62(id uint64)string{
	
	if id==0{
		return "0"
	}
	var result[]byte
	for id>0{
		remainder:=id%62
		result=append([]byte{alphabet[remainder]}, result...)
		id=id/62
	}
	return string(result)
}

func decoder_b62(code string)(uint64, error){

	if code==""{
		return 0,fmt.Errorf("empty short code")
	}

	var result uint64
	// simply gets the max value in the uint64 category, we use to detect and prevent overflow
	max:=^uint64(0)

	for i:=0;i<len(code);i++{
		digit:=strings.IndexByte(alphabet, code[i])
		if digit==-1{
			return 0,fmt.Errorf("Invalide Character in Code base 62")
		}
		d:=uint64(digit)
		if result>(max-d)/62{
			return 0, fmt.Errorf("Decoded ID overFlows.")
		}
		result*=62
		result+=d
	}
	return result,nil
}


func shortenURL(w http.ResponseWriter, r*http.Request){
	if r.Method!=http.MethodPost{
		http.Error(w,"Meth not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req URLRequest
	req_error:=json.NewDecoder(r.Body).Decode(&req)
	if req_error!=nil{
		http.Error(w,"invalid JSON, Son", http.StatusBadRequest)
		return 
	}
	og_url:=req.URL
	// CREATE A REAL CONNECTION : this is not a connection pool
	// create a fucking context:A context allows Go to control operations, such as cancelling a query or setting a timeout.
	ctx := r.Context()
	// Connect to PostgreSQL:
	conn,err:=pgx.Connect(ctx, databaseURL)
	if err!=nil{
		log.Println(err)
		http.Error(w, "Database connection error", http.StatusInternalServerError)
		return
	}
	// close the connection:(schedule a cleanup)
	defer conn.Close(ctx)
	var id int64
	query_err:=conn.QueryRow(ctx, "INSERT INTO urls (original_url) VALUES ($1) RETURNING id", og_url).Scan(&id)
	if query_err!=nil{
		log.Println(query_err)
		http.Error(w, "Database Execution error", http.StatusInternalServerError)
		return
	}
	code:=encoder_b62(uint64(id))
	if code==""{
		http.Error(w, "Code Generation error", http.StatusInternalServerError)
		return
	}
	short_url := "https://" + domain + "/" + code
	response := URLResponse{ShortURL: short_url}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}


func redirect_url(w http.ResponseWriter, r*http.Request){
	if r.Method!=http.MethodGet{
		http.Error(w,"Method not allowed.", http.StatusMethodNotAllowed)
		return 
	}

	var originalURL string
	code:=r.PathValue("code")
	id, decode_error:=decoder_b62(code)
	if decode_error!=nil{
		log.Println(decode_error)
		http.Error(w,"Decoding Error ",http.StatusBadRequest)
		return 
	}
	
	if id==0 || id>uint64(1<<63-1){
		http.Error(w,"Invalid Short code", http.StatusBadRequest)
		return 
	}

	// Connect to the DB:
	ctx := r.Context()
	// Connect to PostgreSQL:
	conn,err:=pgx.Connect(ctx, databaseURL)
	if err!=nil{
		log.Println(err)
		http.Error(w, "Database connection error", http.StatusInternalServerError)
		return
	}
	// close the connection:(schedule a cleanup)
	defer conn.Close(ctx)

	

	db_error:=conn.QueryRow(ctx,"SELECT original_url FROM urls WHERE id=$1", id).Scan(&originalURL)

	if db_error == pgx.ErrNoRows {
        http.Error(w, "URL not found", http.StatusNotFound)
        return
    }
	if db_error!=nil{
		log.Println(db_error)
		http.Error(w,"Database Error", http.StatusInternalServerError)
		return 
	}
	http.Redirect(w, r, originalURL, http.StatusFound)
}

func main(){
	dot_env_err := godotenv.Load()
	if dot_env_err != nil {
		log.Fatal("Error loading .env file")
	}

	databaseURL=os.Getenv("DATABASE_URL")
	http.HandleFunc("GET /",health_check)//this Endpoint is agnostic, basically it will accept GET, POST etc
	http.HandleFunc("POST /short", shortenURL)//this one is ONLY POST
	http.HandleFunc("GET /{code}", redirect_url)//this if ONLY GET 
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Print("Server starting... at port = ($1)", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
