<template>
  <div class="min-h-screen bg-base-200">
    <header class="navbar bg-base-100 shadow-lg">
      <div class="flex-1">
        <NuxtLink to="/" class="btn btn-ghost text-xl">
          Domain Watcher
        </NuxtLink>
      </div>
    </header>
    <main class="container mx-auto p-4">
      <slot />
    </main>
  </div>
</template>
