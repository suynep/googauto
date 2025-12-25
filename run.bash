#!/usr/bin/env bash


while IFS= read -r city; do 
	go run . -search "$1 $city" -number 60;
done < $2



