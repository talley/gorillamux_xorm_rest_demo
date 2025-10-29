package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"myapp/repos"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

var IS_DEBUG = true

func RegisterRoutesAndStartServer(r *mux.Router) {

	var wait time.Duration
	flag.DurationVar(&wait, "graceful-timeout", time.Second*15, "the duration for which the server gracefully wait for existing connections to finish - e.g. 15s or 1m")
	flag.Parse()

	r.HandleFunc("/", HomeHandler)
	r.HandleFunc("/products", ProductsHandler).Methods("GET")
	r.HandleFunc("/products/{id}", ProductHandler).Methods("GET")
	r.HandleFunc("/products", AddProductHandler).Methods("POST")
	r.HandleFunc("/products/{id}", UpdateProductHandler).Methods("PUT")
	r.HandleFunc("/products/{id}", DeleteProductHandler).Methods("DELETE")
	if IS_DEBUG {
		fmt.Println("Debug mode is ON")
		err := r.Walk(func(route *mux.Route, router *mux.Router, ancestors []*mux.Route) error {
			pathTemplate, err := route.GetPathTemplate()
			if err == nil {
				fmt.Println("ROUTE:", pathTemplate)
			}
			pathRegexp, err := route.GetPathRegexp()
			if err == nil {
				fmt.Println("Path regexp:", pathRegexp)
			}
			queriesTemplates, err := route.GetQueriesTemplates()
			if err == nil {
				fmt.Println("Queries templates:", strings.Join(queriesTemplates, ","))
			}
			queriesRegexps, err := route.GetQueriesRegexp()
			if err == nil {
				fmt.Println("Queries regexps:", strings.Join(queriesRegexps, ","))
			}
			methods, err := route.GetMethods()
			if err == nil {
				fmt.Println("Methods:", strings.Join(methods, ","))
			}
			fmt.Println()
			return nil
		})

		if err != nil {
			fmt.Println(err)
		}
	}
	http.Handle("/", r)

	srv := &http.Server{
		Addr: "0.0.0.0:8007",
		//My Note1:Good practice to set timeouts to avoid Slowloris attacks.
		WriteTimeout: time.Second * 15,
		ReadTimeout:  time.Second * 15,
		IdleTimeout:  time.Second * 60,
		Handler:      r, // Pass our instance of gorilla/mux in.
	}

	fmt.Println("Server listening on http://localhost:8007")
	// My Note2: Bind to a port and pass our router in Run our server in a goroutine so that it doesn't block.
	go func() {
		if err := srv.ListenAndServe(); err != nil {
			log.Println(err)
		}
	}()

	c := make(chan os.Signal, 1)
	// My Note3: i will accept graceful shutdowns when quit via SIGINT (Ctrl+C) SIGKILL, SIGQUIT or SIGTERM (Ctrl+/) will not be caught.
	signal.Notify(c, os.Interrupt)

	//My Note4: Block until we receive our signal.
	<-c

	// My Note5: Create a deadline to wait for.
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()

	//My Note6: Doesn't block if no connections, but will otherwise wait until the timeout deadline.
	srv.Shutdown(ctx)

	//My Note7:run srv.Shutdown in a goroutine and block on <-ctx.Done() if your application should wait for other services to finalize based on context cancellation.
	log.Println("shutting down")

	os.Exit(0)
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome to my REST API!"))
}

func ProductsHandler(w http.ResponseWriter, r *http.Request) {
	products, err := repos.GetAllProducts()
	if err != nil {
		http.Error(w, "Failed to fetch products", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(products)
	if err != nil {
		http.Error(w, "Failed to encode products", http.StatusInternalServerError)
	}

}

func ProductHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idParam := vars["id"]
	productID, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}
	product, err := repos.GetProductByID(productID)
	if err != nil {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(product)
	if err != nil {
		http.Error(w, "Failed to encode product", http.StatusInternalServerError)
	}
}

func AddProductHandler(w http.ResponseWriter, r *http.Request) {
	// Ensure caller used POST — router should already enforce this if you used .Methods("POST")
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Limit request size to 1MB (adjust as appropriate)
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var product repos.Product
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		http.Error(w, "Invalid product data", http.StatusBadRequest)
		return
	}

	// Basic validation (example)
	if product.Name == "" {
		http.Error(w, "Missing product name", http.StatusBadRequest)
		return
	}
	if product.Price == 0 {
		http.Error(w, "Missing product price", http.StatusBadRequest)
		return
	}

	if err := repos.CreateProduct(&product); err != nil {
		log.Printf("CreateProduct error: %v", err)
		http.Error(w, "Failed to create product", http.StatusInternalServerError)
		return
	}

	// Encode into buffer first to detect encoding errors before sending headers
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(product); err != nil {
		log.Printf("Encode product response error: %v", err)
		http.Error(w, "Failed to encode product", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if _, err := w.Write(buf.Bytes()); err != nil {
		log.Printf("Response write error: %v", err)
	}
}

func UpdateProductHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idParam := vars["id"]
	productID, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}
	var product repos.Product
	err = json.NewDecoder(r.Body).Decode(&product)
	if err != nil {
		http.Error(w, "Invalid product data", http.StatusBadRequest)
		return
	}
	product.ID = productID
	err = repos.UpdateProduct(&product)
	if err != nil {
		http.Error(w, "Failed to update product", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(product)
	if err != nil {
		http.Error(w, "Failed to encode product", http.StatusInternalServerError)
	}
	w.WriteHeader(http.StatusOK)
}

func DeleteProductHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idParam := vars["id"]
	productID, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}
	var product repos.Product
	err = json.NewDecoder(r.Body).Decode(&product)
	if err != nil {
		http.Error(w, "Invalid product data", http.StatusBadRequest)
		return
	}
	var err3 = repos.HardDeleteProduct(productID)
	if err3 != nil {
		http.Error(w, "Could not delete the product", http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
