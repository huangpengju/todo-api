### 1. "Create todo"

1. route definition

- Url: /api/v1/todos
- Method: POST
- Request: `CreateTodoReq`
- Response: `CreateTodoResp`

2. request definition



```golang
type CreateTodoReq struct {
	Title string `json:"title" validate:"required"`
	Description string `json:"description,optional"`
	Status int `json:"status,optional,default=0"`
}
```


3. response definition



```golang
type CreateTodoResp struct {
	Id int64 `json:"id"`
}
```

### 2. "List todos"

1. route definition

- Url: /api/v1/todos
- Method: GET
- Request: `ListTodoReq`
- Response: `ListTodoResp`

2. request definition



```golang
type ListTodoReq struct {
	Status int `form:"status,optional"`
}
```


3. response definition



```golang
type ListTodoResp struct {
	List []Todo `json:"list"`
}
```

