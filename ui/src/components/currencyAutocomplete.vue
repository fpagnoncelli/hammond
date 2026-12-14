<script>
import { mapState } from 'pinia'
import { useVehiclesStore } from '@state/vehicles'
import { currencyName } from '@utils/currency'
import TextAutocomplete from './textAutocomplete.vue'

// Currency picker: suggests "euros (EUR)" etc. and stores the ISO code (v-model),
// like Buefy's <b-autocomplete field="code"> did.
export default {
  components: { TextAutocomplete },
  props: {
    modelValue: {
      type: String,
      default: '',
    },
    placeholder: {
      type: String,
      default: '',
    },
    required: {
      type: Boolean,
      default: false,
    },
  },
  emits: ['update:modelValue'],
  computed: {
    ...mapState(useVehiclesStore, ['currencyMasters']),
    options() {
      return this.currencyMasters.map((c) => ({ value: c.code, label: currencyName(c.code) }))
    },
  },
}
</script>

<template>
  <TextAutocomplete
    :model-value="modelValue"
    :options="options"
    :placeholder="placeholder"
    :required="required"
    keep-first
    open-on-focus
    @update:model-value="$emit('update:modelValue', $event)"
  />
</template>
