package partition

import (
  "fmt"
  "os/exec"
)

type Partition struct{
  Name                string
  JobIDs              []int{0}
  AverageWaitTime     int
  NumberOfJobsPending int
  
}

func (p Partition) DetermineNodeList() string {

  cmd := exec.Command(
    "sinfo", "-p", p.Name, "-N", "-o", "%N",
  )

  output, err := cmd.CombinedOutput()

  if err != nil{
    fmt.Println(err)
  }

  return string(output)

}


func (p Partition) NumberOfCores() int {
  

  cmd := exec.Command(
    "squeue", "-p", p.Name, "--state", "r", "--format=%i,%C"
  )

  output, err := cmd.CombinedOutput()

  if err != nil{
    fmt.Println(err)
  }

  fmt.Println(string(output))

  return 0
  
}
