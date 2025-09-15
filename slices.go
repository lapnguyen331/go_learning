package main

import "fmt"

func main(){
	//giống array nhưng có điểm mạnh sau :
		//sử dụng fomat là []datatype{values}
		// tạo slices qua 1 array
		//sử dụng make() function
		//truy cập phần tử trong slice tương tự như array

	myslice := [] int{1,2,3,4,5}
	myslice[2] =50 //thay đổi phần tử
	myslice = append(myslice, 1) //thêm phần tử
    newslice := myslice[1:4] //cắt lát giống python

}