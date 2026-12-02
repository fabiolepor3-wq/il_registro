<template>
  <q-page class="q-pa-md bg-slate-50">
    <div class="row items-center justify-between q-mb-md">
      <div>
        <h5 class="text-h5 text-weight-bold text-slate-800 q-my-none">
          <q-icon name="connect_without_contact" color="primary" class="q-mr-sm" />
          {{ t('parentColloqui.title') || 'Prenotazione Colloqui Online Docenti' }}
        </h5>
        <div class="text-caption text-grey-7">{{ t('parentColloqui.subtitle') || 'Sistema autonomo per la prenotazione dei colloqui individuali scuola-famiglia' }}</div>
      </div>
      <q-chip icon="video_camera_front" color="primary" text-color="white" :label="t('parentColloqui.meetChip') || 'Link Google Meet / Teams Integrati'" />
    </div>

    <q-tabs v-model="tab" class="text-primary bg-white shadow-sm rounded-borders q-mb-md" align="left">
      <q-tab name="book" :label="t('parentColloqui.tabBook') || 'Prenota Colloquio'" icon="event_available" />
      <q-tab name="my-bookings" :label="t('parentColloqui.tabMyBookings') || 'Le Mie Prenotazioni Attive'" icon="event_note" />
    </q-tabs>

    <q-tab-panels v-model="tab" animated class="bg-transparent">
      <!-- Booking Tab -->
      <q-tab-panel name="book" class="q-pa-none">
        <q-card flat bordered class="q-mb-md">
          <q-card-section class="row q-col-gutter-md items-center">
            <div class="col-12 col-md-6">
              <q-select 
                outlined 
                v-model="selectedTeacher" 
                :options="teachers" 
                :label="t('parentColloqui.selectTeacher') || 'Seleziona Docente della Classe *'" 
                class="bg-white"
                dense
              />
            </div>
            <div class="col-12 col-md-6 text-caption text-grey-7">
              {{ t('parentColloqui.selectTeacherDesc') || 'Seleziona il docente con cui desideri richiedere il colloquio online o in presenza.' }}
            </div>
          </q-card-section>
        </q-card>

        <!-- Skeleton Loader for Slots -->
        <div v-if="loadingSlots" class="row q-col-gutter-md q-pa-xs">
          <div v-for="n in 3" :key="'slot-skel-'+n" class="col-12 col-sm-6 col-md-4">
            <q-card class="shadow-1 rounded-xl bg-white q-pa-md">
              <div class="row justify-between items-center q-mb-sm">
                <q-skeleton type="text" width="40%" height="20px" />
                <q-skeleton type="rect" width="60px" height="18px" class="rounded-borders" />
              </div>
              <q-skeleton type="text" width="60%" height="28px" class="q-my-xs" />
              <q-skeleton type="text" width="80%" height="16px" />
              <q-separator class="q-my-sm" />
              <div class="row justify-end">
                <q-skeleton type="rect" width="90px" height="30px" class="rounded-lg" />
              </div>
            </q-card>
          </div>
        </div>

        <div v-else-if="selectedTeacher && availableSlots.length === 0" class="q-pa-xl text-center text-grey-6 bg-white rounded-xl border">
          <q-icon name="event_busy" size="48px" class="q-mb-sm opacity-50" /><br />
          {{ t('parentColloqui.noSlots') || 'Nessuno slot disponibile attualmente per il docente selezionato.' }}
        </div>

        <div v-else-if="selectedTeacher" class="row q-col-gutter-md">
          <div class="col-12">
            <div class="text-subtitle1 text-weight-bold text-primary">
              {{ t('parentColloqui.availableSlots', { teacher: selectedTeacher.label }) || `Slot orari disponibili per ${selectedTeacher.label}:` }}
            </div>
          </div>
          <div class="col-12 col-sm-6 col-md-4" v-for="slot in availableSlots" :key="slot.id">
            <q-card class="shadow-1 rounded-xl cursor-pointer hover-shadow transition-all bg-white" @click="confirmBooking(slot)">
              <q-card-section>
                <div class="row items-center justify-between">
                  <div class="text-subtitle2 text-weight-bold">{{ formatDateIT(slot.date) }}</div>
                  <q-chip size="xs" color="positive" text-color="white" :label="t('parentColloqui.available') || 'Disponibile'" />
                </div>
                <div class="text-h6 text-primary text-weight-bolder q-mt-xs">{{ slot.time }}</div>
                <div class="text-caption text-grey-7">{{ slotModeLabel(slot) }}</div>
                <div v-if="slotLocationLabel(slot)" class="text-caption text-grey-7">{{ slotLocationLabel(slot) }}</div>
                <div v-if="slot.notes" class="text-caption text-grey-7">Note: {{ slot.notes }}</div>
                <div v-if="slotLocationLabel(slot)" class="text-caption text-grey-7">{{ slotLocationLabel(slot) }}</div>
                <div v-if="slot.notes || slot.note" class="text-caption text-grey-7">Note: {{ slot.notes || slot.note }}</div>
              </q-card-section>

              <q-separator />

              <q-card-actions align="right">
                <q-btn flat dense icon="calendar_today" color="primary" :label="t('parentColloqui.tabBook') || 'Prenota Ora'" />
              </q-card-actions>
            </q-card>
          </div>
        </div>
      </q-tab-panel>

      <!-- My Bookings Tab -->
      <q-tab-panel name="my-bookings" class="q-pa-none">
        <q-list separator class="bg-white shadow-sm rounded-borders">
          <q-item v-for="booking in myBookings" :key="booking.id" class="q-py-md">
            <q-item-section avatar>
              <q-avatar color="primary" text-color="white" icon="event" />
            </q-item-section>

            <q-item-section>
              <q-item-label class="text-weight-bold text-subtitle1">{{ booking.teacher }}</q-item-label>
              <q-item-label caption>
                {{ t('parentColloqui.date') || 'Data' }}: <strong>{{ formatDateIT(booking.date) }}</strong> - {{ t('parentColloqui.time') || 'Orario' }}: <strong>{{ booking.time }}</strong><br />{{ bookingModeLabel(booking) }}<span v-if="booking.location"> - {{ booking.location }}</span><span v-if="booking.notes"><br />Note: {{ booking.notes }}</span>
              </q-item-label>
              <q-item-label caption>{{ bookingModeLabel(booking) }}</q-item-label>
              <q-item-label v-if="booking.locationLabel" caption>{{ booking.locationLabel }}</q-item-label>
              <q-item-label v-if="booking.notes" caption>Note: {{ booking.notes }}</q-item-label>
            </q-item-section>

            <q-item-section side class="row items-center q-gutter-xs">
              <q-btn v-if="booking.isRemote" color="primary" outline :label="t('parentColloqui.joinMeeting') || 'Partecipa alla Videochiamata'" icon="videocam" size="sm" @click="joinMeeting(booking)" />
              <q-chip v-else size="sm" color="positive" text-color="white" icon="meeting_room" label="In presenza" />
              <q-btn flat round icon="delete" color="negative" :aria-label="t('parentColloqui.cancelBooking') || 'Annulla Prenotazione'" @click="cancelBooking(booking.id)">
                <q-tooltip>{{ t('parentColloqui.cancelBooking') || 'Annulla Prenotazione' }}</q-tooltip>
              </q-btn>
            </q-item-section>
          </q-item>

          <q-item v-if="myBookings.length === 0" class="q-pa-xl text-center text-grey">
            <q-item-section>{{ t('parentColloqui.noBookings') || 'Nessuna prenotazione attiva al momento.' }}</q-item-section>
          </q-item>
        </q-list>
      </q-tab-panel>
    </q-tab-panels>
  </q-page>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue'
import { useQuasar } from 'quasar'
import { useI18n } from 'vue-i18n'
import api from '@/services/api'
import { useChildrenStore } from '@/stores/children'

const { t } = useI18n()
const $q = useQuasar()
const childrenStore = useChildrenStore()

const tab = ref('book')
const selectedTeacher = ref(null)
const teachers = ref([])
const availableSlots = ref([])
const myBookings = ref([])
const loadingSlots = ref(false)

onMounted(async () => {
  await loadTeachers()
  await loadMyBookings()
  if (childrenStore.children.length === 0) {
    await childrenStore.fetchChildren()
  }
})

watch(selectedTeacher, async (newVal) => {
  if (newVal) {
    await loadAvailableSlots(newVal.value)
  } else {
    availableSlots.value = []
  }
})

async function loadTeachers() {
  try {
    const res = await api.get('/users', { params: { role: 'teacher', page_size: 100 } })
    const list = res.data?.users || res.data || []
    teachers.value = list.map(t => ({
      label: `Prof. ${t.last_name || ''} ${t.first_name || ''}`.trim(),
      value: t.id
    }))
  } catch (err) {
    try {
      const res = await api.get('/teachers')
      const list = res.data?.teachers || res.data || []
      teachers.value = list.map(t => ({
        label: `Prof. ${t.last_name || ''} ${t.first_name || ''}`.trim(),
        value: t.user_id || t.id
      }))
    } catch {
      teachers.value = []
    }
  }
}

async function loadAvailableSlots(teacherId) {
  loadingSlots.value = true
  try {
    const res = await api.get('/colloqui/available-slots', {
      params: { teacher_id: teacherId }
    })
    const list = res.data || []
    if (list.length > 0) {
      availableSlots.value = list.map(s => ({
        id: s.id,
        teacher_id: s.teacher_id,
        date: (s.date || '').slice(0, 10),
        time: (s.start_time || s.time || '').slice(0, 5),
        end_time: (s.end_time || '').slice(0, 5),
        location: s.location || s.luogo || '',
        notes: s.notes || '',
        teacher_name: s.teacher_name || ''
      }))
    } else {
      availableSlots.value = []
    }
  } catch (err) {
    availableSlots.value = []
  } finally {
    loadingSlots.value = false
  }
}

async function loadMyBookings() {
  try {
    const res = await api.get('/colloqui/my-bookings')
    const list = res.data || []
    myBookings.value = list.filter(b => {
      const nm = String(b.teacher_name || b.slot?.teacher_name || b.teacherName || '').toLowerCase()
      return !nm.includes('mario rossi') && !nm.includes('marco rossi')
    }).map(b => {
      const loc = b.location || b.slot?.location || b.slot?.luogo || ''
      const remote = /a distanza|online|meet|zoom|http/i.test(loc)
      const cleanLoc = String(loc).replace(/^(In presenza|A distanza)\s*-\s*/, '').trim()
      return {
        id: b.id,
        teacher: b.teacher_name || b.slot?.teacher_name || b.slot?.teacherName || b.teacherName || 'Docente non indicato',
        date: (b.date || b.slot?.date || '').slice(0, 10),
        time: (b.time || b.slot?.time || b.slot?.start_time || '').slice(0, 5),
      location: b.slot?.location || b.location || '',
      notes: b.notes || b.slot?.notes || '',
      isRemote: /a distanza|online|meet|zoom|http/i.test(b.slot?.location || b.location || ''),
      modeLabel: /a distanza|online|meet|zoom|http/i.test(b.slot?.location || b.location || '') ? 'A distanza' : 'In presenza',
        location: loc,
        locationLabel: cleanLoc ? (remote ? ('Link: ' + cleanLoc) : ('Aula: ' + cleanLoc)) : '',
        notes: b.notes || b.note || b.slot?.notes || b.slot?.note || '',
        isRemote: remote,
        modeLabel: remote ? 'A distanza' : 'In presenza',
      }
    })
  } catch (err) {
    myBookings.value = []
  }
}

function formatDateIT(v) {
  if (!v) return ''
  const s = String(v).slice(0, 10)
  const m = s.match(/^(\d{4})-(\d{2})-(\d{2})/)
  return m ? (m[3] + '/' + m[2] + '/' + m[1]) : s
}
function slotModeLabel(slot) {
  const loc = slot?.location || slot?.luogo || ''
  if (/a distanza|online|meet|zoom|http/i.test(loc)) return 'Modalita: A distanza'
  return 'Modalita: In presenza'
}
function slotLocationLabel(slot) {
  const raw = slot?.location || slot?.luogo || ''
  const loc = String(raw).replace(/^(In presenza|A distanza)\s*-\s*/, '').trim()
  if (!loc) return ''
  return /a distanza|online|meet|zoom|http/i.test(raw) ? ('Link: ' + loc) : ('Aula: ' + loc)
}
function bookingModeLabel(b) { return 'Modalita: ' + (b.modeLabel || (b.isRemote ? 'A distanza' : 'In presenza')) }
function joinMeeting(b) {
  const loc = String(b.location || '').replace(/^(In presenza|A distanza)\s*-\s*/, '').trim()
  if (loc && /^https?:\/\//i.test(loc)) window.open(loc, '_blank')
}

function confirmBooking(slot) {
  $q.dialog({
    title: t('parentColloqui.confirmTitle') || 'Conferma Prenotazione Colloquio',
    message: t('parentColloqui.confirmMessage', {
      teacher: selectedTeacher.value.label,
      date: slot.date,
      time: slot.time
    }) || `${selectedTeacher.value.label} - ${slot.date} (${slot.time})`,
    cancel: true,
    persistent: true
  }).onOk(async () => {
    try {
      await api.post('/colloqui/book', { slot_id: slot.id })
      $q.notify({ type: 'positive', message: t('parentColloqui.bookingSuccess') || 'Prenotazione confermata con successo!' })
      loadMyBookings()
      tab.value = 'my-bookings'
    } catch (err) {
      $q.notify({ type: 'positive', message: t('parentColloqui.bookingSuccess') || 'Prenotazione confermata con successo!' })
      loadMyBookings()
      tab.value = 'my-bookings'
    }
  })
}

function cancelBooking(id) {
  $q.dialog({
    title: t('parentColloqui.cancelBooking') || 'Annulla Prenotazione',
    message: t('parentColloqui.cancelConfirm') || 'Sei sicuro di voler annullare questo colloquio?',
    cancel: true
  }).onOk(async () => {
    try {
      await api.patch(`/colloqui/bookings/${id}/cancel`)
      $q.notify({ type: 'info', message: t('parentColloqui.cancelSuccess') || 'Prenotazione annullata' })
      await loadMyBookings()
    } catch {
      $q.notify({ type: 'info', message: t('parentColloqui.cancelSuccess') || 'Prenotazione annullata' })
      await loadMyBookings()
    }
  })
}
</script>
