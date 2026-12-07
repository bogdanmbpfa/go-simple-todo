<script setup lang="ts">
import type { Todo } from '~/composables/useTodos'

const { todos, error, pending, refresh, create, update, remove } = useTodos()

const title = ref('')
const description = ref('')
const creating = ref(false)

const editOpen = ref(false)
const editId = ref<number | null>(null)
const editTitle = ref('')
const editDescription = ref('')
const editCompleted = ref(false)
const saving = ref(false)

const deleteOpen = ref(false)
const deleteTarget = ref<Todo | null>(null)
const deleting = ref(false)

useHead({ title: 'Todos' })

onMounted(() => {
  refresh()
})

async function onCreate() {
  const nextTitle = title.value.trim()
  if (!nextTitle) {
    return
  }
  creating.value = true
  const ok = await create({
    title: nextTitle,
    description: description.value.trim(),
    completed: false
  })
  creating.value = false
  if (ok) {
    title.value = ''
    description.value = ''
  }
}

function openEdit(todo: Todo) {
  editId.value = todo.id
  editTitle.value = todo.title
  editDescription.value = todo.description
  editCompleted.value = todo.completed
  editOpen.value = true
}

async function onSave() {
  const nextTitle = editTitle.value.trim()
  if (editId.value == null || !nextTitle) {
    return
  }
  saving.value = true
  const ok = await update(editId.value, {
    title: nextTitle,
    description: editDescription.value.trim(),
    completed: editCompleted.value
  })
  saving.value = false
  if (ok) {
    editOpen.value = false
  }
}

function openDelete(todo: Todo) {
  deleteTarget.value = todo
  deleteOpen.value = true
}

async function onDelete() {
  if (!deleteTarget.value) {
    return
  }
  deleting.value = true
  const ok = await remove(deleteTarget.value.id)
  deleting.value = false
  if (ok) {
    deleteOpen.value = false
    deleteTarget.value = null
  }
}
</script>

<template>
  <UContainer class="max-w-2xl py-10">
    <h1 class="mb-6 text-2xl font-semibold">
      Todos
    </h1>

    <UAlert
      v-if="error && !editOpen && !deleteOpen"
      color="error"
      variant="subtle"
      :title="error"
      class="mb-4"
    />

    <UCard class="mb-6">
      <form class="space-y-3" @submit.prevent="onCreate">
        <UFormField label="Title" required>
          <UInput
            v-model="title"
            placeholder="What needs doing?"
            class="w-full"
            required
          />
        </UFormField>
        <UFormField label="Description">
          <UTextarea
            v-model="description"
            placeholder="Optional details"
            class="w-full"
            :rows="2"
          />
        </UFormField>
        <UButton type="submit" :loading="creating" :disabled="!title.trim()">
          Add todo
        </UButton>
      </form>
    </UCard>

    <p v-if="pending && todos.length === 0" class="text-muted">
      Loading todos…
    </p>
    <p v-else-if="todos.length === 0" class="text-muted">
      No todos yet.
    </p>

    <ul v-else class="space-y-3">
      <li v-for="todo in todos" :key="todo.id">
        <UCard>
          <div class="flex items-start justify-between gap-4">
            <div class="min-w-0">
              <p class="font-medium" :class="{ 'text-muted line-through': todo.completed }">
                {{ todo.title }}
              </p>
              <p v-if="todo.description" class="mt-1 text-sm text-muted whitespace-pre-wrap">
                {{ todo.description }}
              </p>
              <UBadge
                class="mt-2"
                variant="subtle"
                :color="todo.completed ? 'success' : 'neutral'"
              >
                {{ todo.completed ? 'Completed' : 'Open' }}
              </UBadge>
            </div>
            <div class="flex shrink-0 gap-2">
              <UButton size="sm" color="neutral" variant="outline" @click="openEdit(todo)">
                Edit
              </UButton>
              <UButton size="sm" color="error" variant="outline" @click="openDelete(todo)">
                Delete
              </UButton>
            </div>
          </div>
        </UCard>
      </li>
    </ul>

    <UModal
      v-model:open="editOpen"
      title="Edit todo"
      description="Update the title, description, or completed state."
    >
      <template #body>
        <UAlert
          v-if="error"
          color="error"
          variant="subtle"
          :title="error"
          class="mb-3"
        />
        <form id="edit-todo" class="space-y-3" @submit.prevent="onSave">
          <UFormField label="Title" required>
            <UInput v-model="editTitle" class="w-full" required />
          </UFormField>
          <UFormField label="Description">
            <UTextarea v-model="editDescription" class="w-full" :rows="3" />
          </UFormField>
          <UCheckbox v-model="editCompleted" label="Completed" />
        </form>
      </template>
      <template #footer>
        <div class="flex justify-end gap-2">
          <UButton color="neutral" variant="outline" @click="() => { editOpen = false }">
            Cancel
          </UButton>
          <UButton type="submit" form="edit-todo" :loading="saving" :disabled="!editTitle.trim()">
            Save
          </UButton>
        </div>
      </template>
    </UModal>

    <UModal
      v-model:open="deleteOpen"
      title="Delete todo"
      :description="deleteTarget ? `Delete “${deleteTarget.title}”? This cannot be undone.` : ''"
    >
      <template #body>
        <UAlert
          v-if="error"
          color="error"
          variant="subtle"
          :title="error"
        />
      </template>
      <template #footer>
        <div class="flex justify-end gap-2">
          <UButton color="neutral" variant="outline" @click="() => { deleteOpen = false }">
            Cancel
          </UButton>
          <UButton color="error" :loading="deleting" @click="onDelete">
            Delete
          </UButton>
        </div>
      </template>
    </UModal>
  </UContainer>
</template>
