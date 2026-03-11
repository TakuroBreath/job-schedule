***ЗАДАЧА***

Написать сервис http api
Его задача принимать задачи, отдавать их статус, направлять в топик message broker в другой сервис

HTTP Handlers:

POST /task
    In: {
        name: 'task name'
        type: 'tg/email'
        message: 'text'
        to: 'receiver'
    },
    
    Out: {
        id: 'task id'
    }

GET /tasks
    In: {},
    
    Out: {
    [
    id: 'task id'
    status: 'done/pending'
    ]
    }

GET /tasks/:id
    In: {},
    
    Out: {
        id: 'task id'
        status: 'done/pending'
    }