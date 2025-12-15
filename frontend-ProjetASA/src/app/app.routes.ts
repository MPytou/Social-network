import { Routes } from '@angular/router';
import { LoginComponent } from './pages/login/login.component';
import { RegisterComponent } from './pages/register/register.component';
import { HomeComponent } from './pages/home/home.component';
import { MessagesComponent } from './pages/messages/messages.component';
import { ProfilComponent } from './pages/profil/profil.component';
import { ParametresComponent } from './pages/parametres/parametres.component';

export const routes: Routes = [
    { path: '', component: LoginComponent}, // Page d'accueil
    { path: 'login', component: LoginComponent },
    { path: 'register', component: RegisterComponent },
    { path: 'home', component: HomeComponent }, // Page d'accueil après connexion
    { path: 'messages', component: MessagesComponent },
    { path: 'profile', component: ProfilComponent },
    { path: 'parametres', component: ParametresComponent },
];
