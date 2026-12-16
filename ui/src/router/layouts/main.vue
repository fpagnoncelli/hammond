<script>
import NavBar from '@components/nav-bar.vue'
import OfflineStatus from '@components/offlineStatus.vue'
import WhatsNew from '@components/whatsNew.vue'

export default {
  components: { NavBar, OfflineStatus, WhatsNew },
}
</script>

<template
  ><div>
    <NavBar />
    <OfflineStatus />
    <WhatsNew />
    <div class="section container"> <slot /> </div
  ></div>
</template>
