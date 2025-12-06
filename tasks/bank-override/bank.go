// Copyright © 2016 Alan A. A. Donovan & Brian W. Kernighan.
// License: https://creativecommons.org/licenses/by-nc-sa/4.0/

// See page 261.
//!+

// Package bank provides a concurrency-safe bank with one account.
package bank

import "fmt"

var deposits = make(chan int) // send amount to deposit
var balances = make(chan int) // receive balance

var withdraws = make(chan int)         // receive balance
var withdrawsStatus = make(chan error) // receive balance

func Deposit(amount int) { deposits <- amount }
func Balance() int       { return <-balances }
func Withdraw(ammount int) error {
	withdraws <- ammount
	return <-withdrawsStatus
}

func teller() {
	var balance int // balance is confined to teller goroutine
	for {
		select {
		case amount := <-deposits:
			balance += amount
		case balances <- balance:
		case ammount := <-withdraws:
			if (balance - ammount) < 0 {
				withdrawsStatus <- fmt.Errorf("bbno$")
				break
			}
			balance -= ammount
			withdrawsStatus <- nil
		}
	}
}

func init() {
	go teller() // start the monitor goroutine
}

//!-
