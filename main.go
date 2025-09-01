package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Printf("Domain , hasMX,HasSPF,sprRecord, hasDMARC,dmarcRecord\n")

	for scanner.Scan() {
		checkDomain(scanner.Text())
	}
	if err := scanner.Err() ; err != nil {
		log.Printf("Error:could not read from input: %v \n",err)
	}
}

func checkDomain(domain string) {
	var hasMX , HasSPF , hasDMARC bool
	var spfrecord, dmarcRecord string


	mxRecords , err := net.LookupMX(domain)

	if err != nil {
		log.Printf("Error: %v\n",err)
	}

	if len(mxRecords) > 0 {
		hasMX = true
	}

	txtRecord , err:= net.LookupTXT(domain)

	if err != nil {
		log.Printf("Error: %v",err)
	}
	for _, record := range txtRecord {
		if strings.HasPrefix(record,"v=spf1"){
			HasSPF = true
			spfrecord = record
			break
		}
	}

	dmarcVal ,err := net.LookupTXT("_dmarc."+domain)

	if err != nil {
		log.Printf("Error: %v",err)
	}

	for _, record := range dmarcVal {
		if strings.HasPrefix(record,"v=DMARC1") {
			hasDMARC  = true
			dmarcRecord = record
			break
		}
	}

	fmt.Printf("%v, %v, %v, %v, %v, %v",domain,hasMX,HasSPF,spfrecord,hasDMARC,dmarcRecord)

}