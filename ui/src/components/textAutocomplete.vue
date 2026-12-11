<script>
// A text field with suggestions, like Buefy's <b-autocomplete>: v-model is the
// typed text, and picking a suggestion puts its `value` in the field.
// options: [{ value: 'EUR', label: 'euros (EUR)' }] (label defaults to value).
export default {
  props: {
    modelValue: {
      type: String,
      default: '',
    },
    options: {
      type: Array,
      default: () => [],
    },
    placeholder: {
      type: String,
      default: '',
    },
    required: {
      type: Boolean,
      default: false,
    },
    // Highlight the first suggestion, so Enter picks it.
    keepFirst: {
      type: Boolean,
      default: false,
    },
    openOnFocus: {
      type: Boolean,
      default: false,
    },
    clearable: {
      type: Boolean,
      default: false,
    },
    autofocus: {
      type: Boolean,
      default: false,
    },
  },
  emits: ['update:modelValue', 'select'],
  data() {
    return {
      open: false,
      active: -1,
    }
  },
  computed: {
    filtered() {
      const text = (this.modelValue || '').toLowerCase()
      return this.options.filter(
        (o) => String(o.value).toLowerCase().includes(text) || String(o.label ?? '').toLowerCase().includes(text)
      )
    },
    showMenu() {
      return this.open && this.filtered.length > 0
    },
  },
  watch: {
    filtered() {
      this.active = this.keepFirst && this.filtered.length ? 0 : -1
    },
  },
  methods: {
    onInput(value) {
      this.$emit('update:modelValue', value ?? '')
      this.open = true
    },
    onFocus() {
      if (this.openOnFocus) {
        this.open = true
        this.active = this.keepFirst && this.filtered.length ? 0 : -1
      }
    },
    onBlur() {
      // Let a click on a suggestion land first.
      setTimeout(() => {
        this.open = false
      }, 150)
    },
    pick(option) {
      this.$emit('update:modelValue', String(option.value))
      this.$emit('select', option)
      this.open = false
    },
    move(step) {
      if (!this.showMenu) {
        this.open = true
        return
      }
      const n = this.filtered.length
      this.active = (this.active + step + n) % n
      this.$nextTick(() => {
        const el = this.$refs.menu?.querySelector('.is-active')
        el?.scrollIntoView?.({ block: 'nearest' })
      })
    },
    onEnter(event) {
      if (this.showMenu && this.active >= 0) {
        event.preventDefault()
        this.pick(this.filtered[this.active])
      }
    },
  },
}
</script>

<template>
  <div class="dropdown is-block" :class="{ 'is-active': showMenu }">
    <div class="dropdown-trigger">
      <o-input
        :model-value="modelValue"
        :placeholder="placeholder"
        :required="required"
        :clearable="clearable"
        :autofocus="autofocus"
        autocomplete="off"
        expanded
        @update:model-value="onInput"
        @focus="onFocus"
        @blur="onBlur"
        @keydown.down.prevent="move(1)"
        @keydown.up.prevent="move(-1)"
        @keydown.enter="onEnter"
        @keydown.esc="open = false"
      />
    </div>
    <div class="dropdown-menu" role="listbox">
      <div ref="menu" class="dropdown-content autocomplete-menu">
        <a
          v-for="(option, index) in filtered"
          :key="option.value"
          class="dropdown-item"
          :class="{ 'is-active': index === active }"
          role="option"
          :aria-selected="index === active"
          @mousedown.prevent="pick(option)"
        >
          <slot name="option" :option="option">{{ option.label ?? option.value }}</slot>
        </a>
      </div>
    </div>
  </div>
</template>

<style scoped>
.dropdown {
  position: relative;
}

/* Oruga's theme makes .dropdown-menu fixed (for teleported menus); this one sits under the input. */
.dropdown-menu {
  position: absolute;
  top: 100%;
  left: 0;
  width: 100%;
}

.autocomplete-menu {
  max-height: 200px;
  overflow-y: auto;
}
</style>
