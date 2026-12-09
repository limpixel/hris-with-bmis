# Fix Report: Vue Compiler Errors

## Issues Fixed

### 1. Duplicate `<script setup>` in `App.vue`
- **File**: `apps/web/src/App.vue`
- **Error**: `[plugin:vite:vue] Single file component can contain only one <script setup> element`
- **Fix**: Merged the second `<script setup>` block's content (KPI data, tabs, table data, handler functions) into the first block. File now has exactly one `<script setup lang="ts">` block.

### 2. `v-model` on prop with default in `FilterBar.vue`
- **File**: `apps/web/src/components/FilterBar.vue`
- **Error**: `[plugin:vite:vue] v-model cannot be used on a prop, because local prop bindings are not writable. Use a v-bind binding combined with a v-on listener that emits update:x event instead.`
- **Fix**: Changed `v-model="searchQuery"` to `:model-value="searchQuery" @update:searchQuery="searchQuery = $event"` on the `BaseInput` component.

### Verified Working
- `BaseSelect` `v-model` usages remain working (they use correct `modelValue` prop pattern in `BaseSelect.vue`)
- No duplicate script setup errors
- Type check shows only pre-existing TS7016 declaration file issues (unrelated)

## Files Modified
- `apps/web/src/App.vue` - merged duplicate script block
- `apps/web/src/components/FilterBar.vue` - fixed v-model binding