import { Component } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterModule, Router } from '@angular/router';
import { AuthService } from '../../services/auth.service';

@Component({
  selector: 'app-login',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterModule],
  templateUrl: './login.component.html',
  styleUrls: ['./login.component.css']
})
export class LoginComponent {
  username = '';
  password = '';
  errorMessage = '';
  loading = false;

  constructor(private router: Router, private auth: AuthService) {}

  onLogin() {
    this.errorMessage = '';
    this.loading = true;

    this.auth.login(this.username.trim(), this.password).subscribe(
      (response: any) => {
        this.loading = false;
        if (response) {
          this.router.navigate(['/home']);
        } else {
          this.errorMessage = 'Identifiants invalides ou erreur serveur.';
        }
      },
      (error: any) => {
        this.loading = false;
        this.errorMessage = 'Erreur de connexion au serveur.';
        console.error(error);
      }
    );
  }

  goToRegister() {
    this.router.navigate(['/register']);
  }
}

