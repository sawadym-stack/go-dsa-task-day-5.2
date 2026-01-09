package main

import "fmt"

type Node struct{
	data int
	next *Node
}

type Queue struct{
    front *Node
	rear *Node
}

func (q *Queue) Enqueue(val int){
	newNode:=&Node{data: val}
	if q.rear==nil{
		q.front=newNode
		q.rear=newNode
		fmt.Println("Enqueued:",val)
		return
	}
	q.rear.next=newNode
	q.rear=newNode
	fmt.Println("Enqueued:",val)
}

func (q *Queue) Dequeue()int{
	if q.front==nil{
		fmt.Println("queue Underflow!")
		return  -1
	}

	removed:=q.front.data
	q.front=q.front.next

	if q.front==nil{
		q.rear=nil
	}
	return removed
}

func (q *Queue) Display(){
	if q.front==nil{
		fmt.Println("queue is empty")
		return 
	}
	temp:=q.front
	if temp !=nil{
		fmt.Print(temp.data,"->")
		temp=temp.next
	}
	fmt.Println("nil")
}

func main(){
    q:=Queue{}

	q.Enqueue(10)
	q.Enqueue(20)
	q.Enqueue(30)

	q.Display()
	fmt.Println("Dequeued:",q.Dequeue())
	q.Display()

}