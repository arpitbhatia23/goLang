package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	f,err:=os.Open("example.txt")

	if err!=nil{
		fmt.Print("error in reading file")
		panic(err)
	}

	fileinfo,err:=f.Stat()
   if err !=nil{
	panic(err)
   }
   fmt.Println(fileinfo.Name())
   fmt.Println(fileinfo.Size())
   fmt.Println(fileinfo.IsDir())

 defer f.Close()

//    read file
 buf:=make([]byte,fileinfo.Size())

 d,err:=f.Read(buf)

 if err!=nil{
	panic(err)
 }

 for i := 0; i < len(buf); i++ {
	
	 println(d,string(buf[i]))
 }


 r,err:=os.ReadFile("example.txt")

 if err !=nil{
	panic(err)
 }

 fmt.Println(string(r))

 // read folders

 dir ,err:=os.Open(".")
 if err !=nil{
	panic(err)
 }

fileinfos,err:=dir.ReadDir(1)

if err !=nil{
	panic(err)
 }


 for _,fi:=range fileinfos{

	 fmt.Println(fi.Name())
 }

//  create file

cf,err :=os.Create("example2.txt")

if err!=nil{
	panic(err)
}
defer cf.Close()

// cf.WriteString("hi golang")
// cf.WriteString("hi golang")

// os.WriteFile("example2.txt", []byte("new text"), 0644)
// read write to another file streaming 

sourceFile,err:=os.Open("example.txt")

if err!=nil{
	panic(err)
}

defer sourceFile.Close()

destfile,err:=os.Create("example2.txt")

if err!=nil{
	panic(err)
}

reader:=bufio.NewReader(sourceFile)

writer:=bufio.NewWriter(destfile)

for {
	b,err:=reader.ReadByte()

	if err!=nil{
		if err.Error()!="EOF"{
			
			panic(err)
		}
		break
	}

	fmt.Println(string(b))

	e:=writer.WriteByte(b)
	if e!=nil{
		panic(e)

	}
	
}
writer.Flush()


// delete a file 
Er:=os.Remove("example2.txt")

if Er!=nil{
	panic(Er)
}

}