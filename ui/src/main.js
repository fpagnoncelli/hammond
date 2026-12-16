import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { createHead, VueHeadMixin } from '@unhead/vue/client'
import {
  createOruga,
  Autocomplete,
  Button,
  Checkbox,
  Collapse,
  Datepicker,
  Dialog,
  Field,
  Icon,
  Input,
  Modal,
  Notification,
  Radio,
  Select,
  Switch,
  Table,
  Tag,
  Tooltip,
  Upload,
} from '@oruga-ui/oruga-next'
import { bulmaConfig } from '@oruga-ui/theme-bulma'
import { library } from '@fortawesome/fontawesome-svg-core'
import {
  faCamera,
  faStar,
  faCheck,
  faTimes,
  faArrowUp,
  faArrowRotateLeft,
  faAngleLeft,
  faAngleRight,
  faCalendar,
  faEdit,
  faAngleDown,
  faAngleUp,
  faUpload,
  faExclamationCircle,
  faDownload,
  faPaperclip,
  faEye,
  faEyeSlash,
  faTrash,
  faShare,
  faUserFriends,
  faTimesCircle,
  faCaretDown,
  faCaretUp,
  faChevronLeft,
  faChevronRight,
  faSync,
  faUser,
} from '@fortawesome/free-solid-svg-icons'
import { FontAwesomeIcon } from '@fortawesome/vue-fontawesome'

import router from '@router'
import { initStores } from '@state'
import { initTheme } from '@utils/theme'
import i18n from './i18n'
import App from './app.vue'
import BaseIcon from '@components/_base-icon.vue'

import './design/main.scss'

initTheme()

library.add(
  faCamera,
  faStar,
  faCheck,
  faTimes,
  faArrowUp,
  faArrowRotateLeft,
  faAngleLeft,
  faAngleRight,
  faCalendar,
  faEdit,
  faAngleDown,
  faAngleUp,
  faUpload,
  faExclamationCircle,
  faDownload,
  faPaperclip,
  faEye,
  faEyeSlash,
  faTrash,
  faShare,
  faUserFriends,
  faTimesCircle,
  faCaretDown,
  faCaretUp,
  faChevronLeft,
  faChevronRight,
  faSync,
  faUser
)

const oruga = createOruga(
  {
    ...bulmaConfig,
    iconComponent: 'vue-fontawesome',
    iconPack: 'fas',
  },
  [
    Autocomplete,
    Button,
    Checkbox,
    Collapse,
    Datepicker,
    Dialog,
    Field,
    Icon,
    Input,
    Modal,
    Notification,
    Radio,
    Select,
    Switch,
    Table,
    Tag,
    Tooltip,
    Upload,
  ]
)

const app = createApp(App)

app.component('VueFontawesome', FontAwesomeIcon)
app.component('BaseIcon', BaseIcon)

// Components declare their <title> and meta tags in a `head` option.
app.mixin(VueHeadMixin)

app.use(createPinia())
app.use(createHead())
app.use(i18n)
app.use(oruga)

// Run every store's `init` action before the router resolves the first route.
initStores()

app.use(router)
app.mount('#app')

if (import.meta.env.PROD) {
  navigator.serviceWorker?.register('/sw.js')
}
