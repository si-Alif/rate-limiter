package main

func main(){
	limiter := NewLimiter(4 , 2)
	limiter.Add("192.192.192.01")
	
}