import { Component, OnInit } from '@angular/core';
import { Router, RouterOutlet, NavigationEnd } from '@angular/router';
import { AuthService, User } from './services/auth.service';
import { filter } from 'rxjs/operators';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [RouterOutlet],
  templateUrl: './app.component.html',
  styleUrls: ['./app.component.css']
})
export class AppComponent implements OnInit {
  title = 'ProjetASA';

  currentUser: User | null = null;
  avatarLetter = '?';
  isLoginPage = false;

  constructor(private router: Router, private auth: AuthService) {}

  ngOnInit(): void {
    // Apply saved dark mode preference
    const dark = localStorage.getItem('darkMode') === 'true';
    if (dark) document.body.classList.add('dark-mode');
    this.currentUser = this.auth.getCurrentUser();
    const name = this.currentUser?.username || 'Invité';
    this.avatarLetter = name.charAt(0).toUpperCase();

    // Track route changes to detect login page
    this.router.events.pipe(
      filter(event => event instanceof NavigationEnd)
    ).subscribe((event: any) => {
      this.isLoginPage = event.urlAfterRedirects === '/login' || event.urlAfterRedirects === '/register';
    });

    // Check initial route
    this.isLoginPage = this.router.url === '/login' || this.router.url === '/register';
  }

  logout(): void {
    this.auth.logout();
  }
}
