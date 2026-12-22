import { createRouter, createWebHistory } from 'vue-router'
import HomeView from '../views/HomeView.vue'
import SearchView from '../views/SearchView.vue'
import PlaylistView from '../views/PlaylistView.vue'
import LoginView from '../views/LoginView.vue'
import HistoryView from '../views/HistoryView.vue'
import LibraryView from '../views/LibraryView.vue'
import FollowListView from '../views/FollowListView.vue'
import EventsView from '../views/EventsView.vue'

export default createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'home', component: HomeView },
    { path: '/search', name: 'search', component: SearchView },
    { path: '/library', name: 'library', component: LibraryView },
    { path: '/history', name: 'history', component: HistoryView },
    { path: '/playlist/:id', name: 'playlist', component: PlaylistView },
    { path: '/account', name: 'account', component: LoginView },
    { path: '/account/follows', name: 'follows', component: FollowListView },
    { path: '/account/followeds', name: 'followeds', component: FollowListView },
    { path: '/account/events', name: 'events', component: EventsView },
    { path: '/login', redirect: '/account' },
  ],
  scrollBehavior: () => ({ top: 0 }),
})
