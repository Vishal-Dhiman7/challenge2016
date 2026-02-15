--------**Basic Idea**--------
This project implements a hierarchical distributor permission system based on geography.

The system reads a CSV file containing country, province, and city data and loads it into memory. Using this geographic structure, distributors can define which regions they are allowed (or not allowed) to operate in.

Each distributor can:
Include a country, province, or city
Exclude a country, province, or city
Inherit permissions from a parent distributor

The key rule is:
A child distributor can never have permissions outside its parent’s scope. while including country, city or province, it should not be allowed to include any region which is not allowed by parent.# qube-cinema-assessment
