export interface Todo {
  id: number
  title: string
  description: string
  completed: boolean
  createdAt: string
  updatedAt: string
}

export interface TodoInput {
  title: string
  description: string
  completed: boolean
}

function errorMessage(err: unknown): string {
  if (err && typeof err === 'object' && 'data' in err) {
    const data = (err as { data?: { error?: string } }).data
    if (data?.error) {
      return data.error
    }
  }
  return 'Request failed. Check that the API is running.'
}

export function useTodos() {
  const config = useRuntimeConfig()
  const todos = useState<Todo[]>('todos', () => [])
  const error = ref<string | null>(null)
  const pending = ref(true)

  function url(path = '') {
    return `${config.public.apiBase}/todos${path}`
  }

  async function refresh() {
    pending.value = true
    error.value = null
    try {
      todos.value = await $fetch<Todo[]>(url())
    } catch (err) {
      error.value = errorMessage(err)
    } finally {
      pending.value = false
    }
  }

  async function create(input: TodoInput) {
    error.value = null
    try {
      await $fetch(url(), { method: 'POST', body: input })
      await refresh()
      return true
    } catch (err) {
      error.value = errorMessage(err)
      return false
    }
  }

  async function update(id: number, input: TodoInput) {
    error.value = null
    try {
      await $fetch(url(`/${id}`), { method: 'PUT', body: input })
      await refresh()
      return true
    } catch (err) {
      error.value = errorMessage(err)
      return false
    }
  }

  async function remove(id: number) {
    error.value = null
    try {
      await $fetch(url(`/${id}`), { method: 'DELETE' })
      await refresh()
      return true
    } catch (err) {
      error.value = errorMessage(err)
      return false
    }
  }

  return { todos, error, pending, refresh, create, update, remove }
}
