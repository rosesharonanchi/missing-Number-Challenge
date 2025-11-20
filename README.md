# Missing Number Finder

## Challenge Overview
This program solves the challenge of finding all missing numbers within an array of unsorted integers, assuming the sequence runs from a defined smallest number to a defined biggest number (e.g., 1 to 100).

## Solution Concept
First, we sort the list to find the start and end numbers, and build a quick reference list of every number we actually have. Then, we check every number in the ideal sequence (from start to end) against that reference to find the gaps

## Algorithm Summary

1.  **Sort the Array (Preparation):** The input array is sorted to instantly identify the definitive smallest and biggest numbers.
2.  **Create Existence Map (The Look-Up Tool):** All numbers present in the input array are loaded into a Hash Map (a Go `map`). This structure allows for an instantaneous check of existence.
3.  **Range Check (Discovery):** A loop runs from the smallest number up to the biggest number. For every number in this ideal sequence, the program checks the Hash Map. If the number is **not found** in the map, it is recorded as a missing number.

## How to Run
1. Save the Go code as `main.go`.
2. Execute from your terminal:
go run main.go