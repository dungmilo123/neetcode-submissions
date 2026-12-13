type DynamicArray struct {
	data []int
	length int
	capacity int

}

func NewDynamicArray(capacity int) *DynamicArray {
	return &DynamicArray{
		data: make([]int, capacity),
		length: 0,
		capacity: capacity,
	}
}

func (da *DynamicArray) Get(i int) int {
	return da.data[i]
}

func (da *DynamicArray) Set(i int, n int) {
	da.data[i] = n
}

func (da *DynamicArray) Pushback(n int) {
	if da.length == da.capacity {
		da.resize()
	}
	da.data[da.length] = n
	da.length++
}

func (da *DynamicArray) Popback() int {
	result := da.data[da.length-1]
	da.data[da.length-1] = 0
	da.length -=1
	return result
}

func (da *DynamicArray) resize() {
	newCapacity := da.capacity * 2
	if newCapacity == 0 {
		newCapacity = 1
	}
	newData := make([]int, newCapacity)
	copy(newData, da.data[:da.length])
	da.data = newData
	da.capacity = newCapacity
}

func (da *DynamicArray) GetSize() int {
	return da.length
}

func (da *DynamicArray) GetCapacity() int {
	return da.capacity
}
