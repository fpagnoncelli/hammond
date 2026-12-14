<script>
import NavBar from '@components/nav-bar.vue'
import OfflineStatus from '@components/offlineStatus.vue'

export default {
  components: { NavBar, OfflineStatus },
}
</script>

<template
  ><div>
    <NavBar />
    <OfflineStatus />
    <div class="section container"> <slot /> </div
  ></div>
</template>
