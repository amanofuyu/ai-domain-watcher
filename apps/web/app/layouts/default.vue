<template>
  <div class="min-h-screen bg-base-200">
    <header class="navbar bg-base-100 shadow-lg">
      <div class="flex-1">
        <NuxtLink to="/" class="btn btn-ghost text-xl">
          Domain Watcher
        </NuxtLink>
      </div>
    </header>
    <main class="container mx-auto px-2 py-3 sm:px-4 sm:py-4">
      <slot />
    </main>
  </div>
</template>
