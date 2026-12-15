<script>
import axios from "axios";
import { toastError, toastSuccess } from "@utils/notify";

// Keys for programs and calendars. A new key is shown once, then only its last characters.
export default {
  data() {
    return {
      keys: [],
      name: "",
      canWrite: false,
      created: null,
      working: false,
    };
  },
  computed: {
    calendarUrl() {
      return (
        this.created &&
        `${window.location.origin}/api/calendar/${this.created}.ics`
      );
    },
  },
  mounted() {
    this.load();
  },
  methods: {
    load() {
      axios
        .get("/api/me/apikeys")
        .then((response) => {
          this.keys = response.data;
        })
        .catch((err) => console.log(err));
    },
    async create() {
      this.working = true;
      try {
        const response = await axios.post("/api/me/apikeys", {
          name: this.name.trim(),
          canWrite: this.canWrite,
        });
        this.created = response.data.key;
        this.name = "";
        this.canWrite = false;
        this.load();
      } catch (ex) {
        toastError(ex);
      } finally {
        this.working = false;
      }
    },
    async remove(key) {
      if (!window.confirm(this.$t("apikeys.deleteconfirm", [key.name]))) return;
      try {
        await axios.delete(`/api/me/apikeys/${key.id}`);
        this.load();
      } catch (ex) {
        toastError(ex);
      }
    },
    async copy(text) {
      try {
        await navigator.clipboard.writeText(text);
        toastSuccess(this.$t("apikeys.copied"));
      } catch {
        // Without a secure context the text stays there to copy by hand.
      }
    },
  },
};
</script>

<template>
  <div class="box">
    <h1 class="subtitle">{{ $t("apikeys.title") }}</h1>
    <p class="help mb-4">
      {{ $t("apikeys.intro") }}
      <a href="/api/openapi.yaml" target="_blank">{{ $t("apikeys.docs") }}</a>
    </p>
    <div v-if="created" class="mb-5">
      <p class="has-text-weight-semibold mb-2">{{ $t("apikeys.created") }}</p>
      <div class="field has-addons">
        <div class="control is-expanded">
          <input class="input" :value="created" readonly />
        </div>
        <div class="control">
          <button type="button" class="button" @click="copy(created)">
            {{ $t("apikeys.copy") }}
          </button>
        </div>
      </div>
      <label class="label">{{ $t("apikeys.calendar") }}</label>
      <div class="field has-addons mb-1">
        <div class="control is-expanded">
          <input class="input" :value="calendarUrl" readonly />
        </div>
        <div class="control">
          <button type="button" class="button" @click="copy(calendarUrl)">
            {{ $t("apikeys.copy") }}
          </button>
        </div>
      </div>
      <p class="help">{{ $t("apikeys.calendarhint") }}</p>
    </div>
    <table v-if="keys.length" class="table is-fullwidth is-narrow">
      <tbody>
        <tr v-for="key in keys" :key="key.id">
          <td>
            {{ key.name }} <span class="has-text-grey">…{{ key.hint }}</span>
          </td>
          <td>
            {{ $t(key.canWrite ? "apikeys.readwrite" : "apikeys.readonly") }}
          </td>
          <td class="has-text-grey">
            {{
              key.lastUsedAt
                ? $t("apikeys.lastused", [
                    new Date(key.lastUsedAt).toLocaleDateString(),
                  ])
                : $t("apikeys.never")
            }}
          </td>
          <td class="has-text-right">
            <o-button
              size="small"
              variant="danger"
              outlined
              @click="remove(key)"
              >{{ $t("delete") }}</o-button
            >
          </td>
        </tr>
      </tbody>
    </table>
    <form @submit.prevent="create">
      <o-field :label="$t('name')">
        <o-input
          v-model="name"
          maxlength="100"
          :has-counter="false"
          required
          expanded
        />
      </o-field>
      <o-field :message="$t('apikeys.writehint')">
        <o-checkbox v-model="canWrite">{{ $t("apikeys.canwrite") }}</o-checkbox>
      </o-field>
      <o-button
        type="submit"
        variant="primary"
        :disabled="working || !name.trim()"
        >{{ $t("apikeys.create") }}</o-button
      >
    </form>
  </div>
</template>
